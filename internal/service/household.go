package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/auth"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func HouseholdGetAllForUser(ctx context.Context, conn *pgxpool.Pool, uid domain.UID) ([]domain.HouseholdMetadata, error) {

	queries := dbgen.New(conn)

	metadata, err := db.HouseholdGetAllByUserID(ctx, queries, uid)
	if err != nil {
		return nil, apperr.Of(err)
	}

	return metadata, nil
}

func HouseholdCreate(ctx context.Context, conn *pgxpool.Pool, metadata domain.HouseholdMetadata) (*domain.HouseholdMetadata, error) {

	currentUserID := auth.GetUserID(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to being transcation")
		return nil, apperr.CodeBeginTx.CausedBy(err)
	}
	defer db.SafeRollback(ctx, tx)

	queries := dbgen.New(tx)

	// create the household
	log.Debug().Msg("creating household...")
	created, err := db.HouseholdCreate(ctx, queries, metadata)
	if err != nil {
		err = apperr.Of(err)
		log.Err(err).Msg("failed to create household")
		return nil, err
	}
	log.Info().Stringer("guid", created.Guid).Msg("successfully created household")

	// the creating user needs a member record
	log.Debug().Int64("householdPKID", created.PK).Str("user", string(currentUserID)).Msg("creating household member for user")
	err = db.HouseholdMemberCreate(ctx, queries, currentUserID, created.PK)
	if err != nil {
		log.Err(err).Msg("failed to create household member record")
		return nil, apperr.Of(err)
	}

	// create the initial expense window
	_, err = db.ExpenseWindowCreateWithHouseholdPK(ctx, queries, created.PK, domain.ExpenseWindowMetadata{
		StartDate: time.Now(),
		PaidDate:  nil,
	})
	if err != nil {
		err = apperr.Of(err)
		log.Err(err).Msg("failed to create initial expense window for household")
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx.CausedBy(err)
	}

	return created, nil
}
