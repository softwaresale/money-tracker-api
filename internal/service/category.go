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

func ExpenseCategoryCreate(ctx context.Context, conn *pgxpool.Pool, householdGUID ksid.ID, dto domain.ExpenseCategoryCreateDTO) (*domain.ExpenseCategoryMetadata, error) {
	queries := dbgen.New(conn)

	category, err := db.ExpenseCategoryCreateWithHouseholdGuid(ctx, queries, householdGUID, dto)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to create new expense cateogry")
		return nil, apperr.Of(err).WithMsg("failed to create expense category")
	}

	return category, nil
}

func ExpenseCategoryGetAllByHouseholdGUID(ctx context.Context, conn *pgxpool.Pool, householdGUID ksid.ID) ([]domain.ExpenseCategoryMetadata, error) {
	queries := dbgen.New(conn)

	entities, err := db.ExpenseCategoryGetAllByHouseholdGuid(ctx, queries, householdGUID)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to get expense categories for household")
		return nil, apperr.Of(err).WithMsg("failed to get expense categories for household")
	}

	return entities, nil
}

func ExpenseCategoryGetByGUID(ctx context.Context, conn *pgxpool.Pool, categoryGUID ksid.ID) (*domain.ExpenseCategory, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx.CausedBy(err)
	}

	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	metadata, err := db.ExpenseCategoryGetByGuid(ctx, queries, categoryGUID)
	if err != nil {
		log.Err(err).Stringer("categoryGUID", categoryGUID).Msg("failed to get expense category metadata")
		return nil, apperr.Of(err).WithMsg("failed to retrieve category metadata")
	}

	if err = txn.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx.CausedBy(err)
	}

	return &domain.ExpenseCategory{
		ExpenseCategoryMetadata: *metadata,
	}, nil
}
