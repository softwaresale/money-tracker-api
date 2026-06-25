package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maruel/ksid"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/auth"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/ops"
)

func HouseholdGetAllForUser(ctx context.Context, conn *pgxpool.Pool, uid domain.UID) ([]domain.HouseholdMetadata, error) {

	queries := dbgen.New(conn)

	metadata, err := db.HouseholdGetAllByUserID(ctx, queries, uid)
	if err != nil {
		return nil, apperr.Of(err)
	}

	return metadata, nil
}

func HouseholdGetMetadataByGuid(ctx context.Context, conn *pgxpool.Pool, guid ksid.ID) (*domain.HouseholdMetadata, error) {

	queries := dbgen.New(conn)

	metadata, err := ops.HouseholdGetMetadataByGuid(ctx, queries, guid)
	if err != nil {
		log.Err(err).Stringer("householdGUID", guid).Msg("failed to get household metadata")
		return nil, apperr.Of(err).WithMsg("failed to get household metadata")
	}

	return metadata, nil
}

func HouseholdGetByGuid(ctx context.Context, conn *pgxpool.Pool, guid ksid.ID) (*domain.Household, error) {

	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, tx)

	queries := dbgen.New(tx)

	metadata, err := ops.HouseholdGetMetadataByGuid(ctx, queries, guid)
	if err != nil {
		log.Err(err).Stringer("householdGUID", guid).Msg("failed to get household metadata")
		return nil, apperr.Of(err).WithMsg("failed to get household metadata")
	}

	currentWindow, err := ops.ExpenseWindowkGetUnpaidByHouseholdPK(ctx, queries, metadata.PK)
	if err != nil {
		log.Err(err).Stringer("householdGUID", metadata.Guid).Msg("failed to get current unpaid window for household")
		return nil, apperr.Of(err).WithMsg("failed to get window for household")
	}

	recentWindows, err := db.ExpenseWindowGetByHouseholdPKID(ctx, queries, metadata.PK, 5)
	if err != nil {
		log.Err(err).Stringer("householdGUID", guid).Msg("failed to get recent expense windows for household")
		return nil, apperr.Of(err).WithMsg("failed to get recent windows for household")
	}

	if err := tx.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx
	}

	return &domain.Household{
		HouseholdMetadata: *metadata,
		CurrentWindow:     *currentWindow,
		RecentWindows:     recentWindows,
	}, nil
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

func HouseholdGetMembersByGuid(ctx context.Context, conn *pgxpool.Pool, householdGUID ksid.ID) ([]domain.AppUser, error) {

	queries := dbgen.New(conn)

	members, err := db.HouseholdGetMembersByGuid(ctx, queries, householdGUID)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to get members for household")
		return nil, apperr.Of(err).WithMsg("failed to get household members")
	}

	return members, nil
}
