package page

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/ops"
)

func HouseholdViewGet(ctx context.Context, conn *pgxpool.Pool, householdGuid ksid.ID) (*domain.Household, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		return nil, apperr.CodeBeginTx.CausedBy(err)
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	// get the household metadata
	householdMetadata, err := db.HouseholdGetByGuid(ctx, queries, householdGuid)
	if err != nil {
		return nil, apperr.Of(err).WithMsg("failed to get household metadata")
	}

	// now that we have that, find the active expense window
	activeExpenseWindow, err := ops.ExpenseWindowkGetUnpaidByHouseholdPK(ctx, queries, householdMetadata.PK)
	if err != nil {
		return nil, apperr.Of(err).WithMsg("failed to get active expense window for household")
	}

	household := domain.Household{
		HouseholdMetadata: *householdMetadata,
		CurrentWindow:     *activeExpenseWindow,
	}

	if err = txn.Commit(ctx); err != nil {
		return nil, apperr.Of(err)
	}

	return &household, nil
}
