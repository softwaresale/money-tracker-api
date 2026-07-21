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

func FixedExpenseCreateWithHouseholdGUID(ctx context.Context, conn *pgxpool.Pool, householdGUID ksid.ID, dto domain.FixedExpenseCreateDTO) (*domain.FixedExpenseMetadata, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	fixedExpense, err := db.FixedExpenseCreateWithHouseholdGUID(ctx, queries, householdGUID, dto)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to create fixed expense for household")
		return nil, apperr.Of(err).WithMsg("failed to create fixed expense for household")
	}

	err = db.FixedExpenseInstantiateForCurrentWindowByFixedExpensePKID(ctx, queries, fixedExpense.PK)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to instantiate newly created fixed expense")
		return nil, apperr.Of(err).WithMsg("failed to instantiate fixed expense for current expense window")
	}

	if err = txn.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx
	}

	return fixedExpense, nil
}

func FixedExpenseGetAllByHouseholdGUID(ctx context.Context, conn *pgxpool.Pool, householdGUID ksid.ID) ([]domain.FixedExpense, error) {
	queries := dbgen.New(conn)

	fixedExpenses, err := db.FixedExpenseGetAllMetadataByHouseholdGUIDWithCategoryAndUser(ctx, queries, householdGUID)
	if err != nil {
		log.Err(err).Stringer("householdGUID", householdGUID).Msg("failed to retrieve fixed expenses for household")
		return nil, apperr.Of(err).WithMsg("failed to retrieve fixed expenses for households")
	}

	return fixedExpenses, nil
}

func VariableExpenseDeleteByGUID(ctx context.Context, conn *pgxpool.Pool, expenseGUID ksid.ID) error {
	queries := dbgen.New(conn)

	err := db.VariableExpenseDeleteByGUID(ctx, queries, expenseGUID)
	if err != nil {
		log.Err(err).Stringer("expenseGUID", expenseGUID).Msg("failed to delete variable expense")
		return apperr.Of(err).WithMsg("failed to delete variable expense")
	}

	return nil
}
