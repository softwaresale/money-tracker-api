package db

import (
	"context"

	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseWindowSettleGetUserCategoryResponsibilities(ctx context.Context, querier dbgen.Querier, householdPKID int64, windowPKID int64) ([]domain.WindowSettleUserCategoryContribution, error) {

	rows, err := querier.WindowSettleUserCategoryResponsibilities(ctx, dbgen.WindowSettleUserCategoryResponsibilitiesParams{
		HouseholdPkid:     householdPKID,
		ExpenseWindowPkid: windowPKID,
	})
	if err != nil {
		return nil, err
	}

	contributes := make([]domain.WindowSettleUserCategoryContribution, len(rows))
	for idx := range rows {
		expenseCategoryEntityToDomain(&contributes[idx].Category, &rows[idx].ExpenseCategory)
		appUserEntityToDomain(&contributes[idx].User, &rows[idx].AppUser)

		contributes[idx].CategoryTotal.FromDeciaml(rows[idx].CategoryTotal)
		contributes[idx].UserTotal.FromDeciaml(rows[idx].UserTotal)
		contributes[idx].UserResponsibility.FromDeciaml(rows[idx].UserResponsibility)
		contributes[idx].UserContribution.FromDecimal(rows[idx].UserContribution)
	}

	return contributes, nil
}
