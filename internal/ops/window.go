package ops

import (
	"context"
	"time"

	"github.com/maruel/ksid"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseWindowCreateForHouseholdPK(ctx context.Context, querier dbgen.Querier, householdPK int64) (*domain.ExpenseWindowMetadata, error) {

	// create the expense window
	expenseWindowMetadata, err := db.ExpenseWindowCreateWithHouseholdPK(ctx, querier, householdPK, domain.ExpenseWindowMetadata{
		StartDate: time.Now(),
		PaidDate:  nil,
	})
	if err != nil {
		log.Err(err).Msg("failed to create expense window for household")
		return nil, apperr.Of(err).WithMsg("failed to create expense window for household")
	}

	// instantiate fixed expenses into this window
	err = db.ExpenseWindowInstantiateFixedExpenses(ctx, querier, householdPK, expenseWindowMetadata.PK)
	if err != nil {
		log.Err(err).Msg("failed to instantiate fixed expenses for window")
		return nil, apperr.Of(err).WithMsg("failed to instantiate fixed expenses for window")
	}

	return expenseWindowMetadata, nil
}

func ExpenseWindowkGetUnpaidByHouseholdPK(ctx context.Context, querier dbgen.Querier, householdPK int64) (*domain.ExpenseWindow, error) {

	// get expense metadata
	windowMetadata, err := db.ExpenseWindowGetUnpaidByHouseholdPKID(ctx, querier, householdPK)
	if err != nil {
		return nil, apperr.Of(err).WithMsg("failed to get unpaid expense window metadata for household")
	}

	variableExpenses, fixedExpenses, err := expenseWindowGetExpensesForWindowPK(ctx, querier, windowMetadata.PK)
	if err != nil {
		return nil, err
	}

	window := domain.ExpenseWindow{
		ExpenseWindowMetadata: *windowMetadata,
		VariableExpenses:      variableExpenses,
		FixedExpenses:         fixedExpenses,
	}

	return &window, nil
}

func ExpenseWindowGetByGUID(ctx context.Context, querier dbgen.Querier, windowGUID ksid.ID) (*domain.ExpenseWindow, error) {

	windowMetadata, err := db.ExpenseWindowGetByGUID(ctx, querier, windowGUID)
	if err != nil {
		return nil, apperr.Of(err).WithMsg("failed to get window metadata")
	}

	variableExpenses, fixedExpenses, err := expenseWindowGetExpensesForWindowPK(ctx, querier, windowMetadata.PK)
	if err != nil {
		return nil, err
	}

	window := domain.ExpenseWindow{
		ExpenseWindowMetadata: *windowMetadata,
		VariableExpenses:      variableExpenses,
		FixedExpenses:         fixedExpenses,
	}

	return &window, nil
}

func expenseWindowGetExpensesForWindowPK(ctx context.Context, querier dbgen.Querier, windowPK int64) ([]domain.VariableExpense, []domain.FixedExpenseInstance, error) {
	// find all releated expenses
	variableExpenses, err := db.VariableExpenseGetAllByWindowPKIDWithCategoryAndUser(ctx, querier, windowPK)
	if err != nil {
		return nil, nil, apperr.Of(err).WithMsg("failed to load variable expenses for window")
	}

	fixedExpenses, err := db.FixedExpensesGetAllInstancesByWindowWithCategoryAndUser(ctx, querier, windowPK)
	if err != nil {
		return nil, nil, apperr.Of(err).WithMsg("failed to load fixed expenses for window")
	}

	return variableExpenses, fixedExpenses, nil
}
