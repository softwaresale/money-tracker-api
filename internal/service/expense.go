package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maruel/ksid"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func VariableExpenseCreateWithWindowGUID(ctx context.Context, conn *pgxpool.Pool, windowGUID ksid.ID, dto domain.VariableExpenseCreateDTO) (*domain.VariableExpense, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	querier := dbgen.New(txn)

	metadata, err := db.VariableExpenseCreateWithWindowGUID(ctx, querier, windowGUID, dto)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID)
		return nil, apperr.Of(err).WithMsg("failed to create expense")
	}

	expense, err := db.VariableExpenseGetByPKID(ctx, querier, metadata.PK)
	if err != nil {
		log.Err(err).Msg("failed to retrieve created expense by PKID")
		return nil, apperr.Of(err).WithMsg("failed to retrieve created expense")
	}

	if err = txn.Commit(ctx); err != nil {
		return nil, apperr.CodeCommitTx
	}

	return expense, nil
}
