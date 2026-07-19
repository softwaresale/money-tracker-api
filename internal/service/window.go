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
	"github.com/softwaresale/money-tracker-api/internal/ops"
)

func ExpenseWindowGetiUnpaidByHouseholdPK(ctx context.Context, conn *pgxpool.Pool, householdPKID int64) (*domain.ExpenseWindow, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		return nil, apperr.CodeBeginTx.CausedBy(err)
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	expenseWindow, err := ops.ExpenseWindowkGetUnpaidByHouseholdPK(ctx, queries, householdPKID)
	if err != nil {
		return nil, apperr.Of(err).WithMsg("failed to get unpaid expense window")
	}

	if err = txn.Commit(ctx); err != nil {
		return nil, apperr.CodeCommitTx.CausedBy(err)
	}

	return expenseWindow, nil
}

func ExpenseWindowGetByGuid(ctx context.Context, conn *pgxpool.Pool, windowGUID ksid.ID) (*domain.ExpenseWindow, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	expenseWindow, err := ops.ExpenseWindowGetByGUID(ctx, queries, windowGUID)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to get expense window")
		return nil, apperr.Of(err).WithMsg("filed to get expense window")
	}

	if err = txn.Commit(ctx); err != nil {
		return nil, apperr.CodeCommitTx
	}

	return expenseWindow, nil
}

func ExpenseWindowSummaryGetByWindowGUID(ctx context.Context, conn *pgxpool.Pool, windowGUID ksid.ID) (*domain.ExpenseWindowSummary, error) {
	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	expenseWindow, err := ops.ExpenseWindowGetByGUID(ctx, queries, windowGUID)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to get expense window")
		return nil, apperr.Of(err).WithMsg("filed to get expense window")
	}

	summary, err := db.ExpenseWindowSummaryGetByWindowPKID(ctx, queries, expenseWindow.PK)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to derive window summary")
		return nil, apperr.Of(err).WithMsg("failed to get window summary")
	}

	if err = txn.Commit(ctx); err != nil {
		return nil, apperr.CodeCommitTx
	}

	return summary, nil
}
