package db

import (
	"context"

	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseWindowSummaryGetByWindowPKID(ctx context.Context, querier dbgen.Querier, windowPKID int64) (*domain.ExpenseWindowSummary, error) {
	var summary domain.ExpenseWindowSummary

	// total spending
	totalSpendingRow, err := querier.ExpenseWindowdSummaryTotalSpending(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	summary.Total = domain.DollarAmount{
		Dollars: int(totalSpendingRow.TotalDollars),
		Cents:   int(totalSpendingRow.TotalCents),
	}
	summary.Total.Normalize()

	// totals by user
	userTotalRows, err := querier.ExpenseWindowSummaryGetTotalSpendingByUser(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	userTotals := make([]domain.UserSpending, len(userTotalRows))
	for idx := range userTotalRows {
		appUserEntityToDomain(&userTotals[idx].User, &userTotalRows[idx].AppUser)
		userTotals[idx].Total = domain.DollarAmount{
			Dollars: int(userTotalRows[idx].TotalDollars),
			Cents:   int(userTotalRows[idx].TotalCents),
		}
		userTotals[idx].Total.Normalize()
	}
	summary.ByUser = userTotals

	// category total
	categoryTotalRows, err := querier.ExpenseWindowSummaryGetTotalSpendingByCategory(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	categoryTotals := make([]domain.CategoryTotal, len(categoryTotalRows))
	for idx := range categoryTotalRows {
		categoryTotals[idx].Total = domain.DollarAmount{
			Dollars: int(categoryTotalRows[idx].TotalDollars),
			Cents:   int(categoryTotalRows[idx].TotalCents),
		}
		categoryTotals[idx].Total.Normalize()

		row := &categoryTotalRows[idx]

		if row.ExpenseCategoryPkid.Valid {
			categoryTotals[idx].Category = domain.ExpenseCategoryMetadata{
				PK:          row.ExpenseCategoryPkid.Int64,
				Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
				Name:        row.ExpenseCategoryName.String,
				Description: row.ExpenseCategoryDescription.String,
				Color:       row.ExpenseCategoryColor.String,
			}
		}
	}
	summary.ByCategory = categoryTotals

	userCategoryRows, err := querier.ExpenseWindowSummaryGetUserSpendingByCategory(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	summary.UserCategory = mapUserCategoryRows(userCategoryRows)

	return &summary, nil
}

func mapUserCategoryRows(rows []dbgen.ExpenseWindowSummaryGetUserSpendingByCategoryRow) []domain.UserCategoryTotals {

	byUser := make(map[string][]*dbgen.ExpenseWindowSummaryGetUserSpendingByCategoryRow)

	for idx := range rows {
		byUser[rows[idx].AppUser.Uid] = append(byUser[rows[idx].AppUser.Uid], &rows[idx])
	}

	totals := make([]domain.UserCategoryTotals, 0)

	for _, relatedRows := range byUser {

		user := appUserEntityToDomain(nil, &relatedRows[0].AppUser)

		categoryTotals := make([]domain.CategoryTotal, len(relatedRows))

		for idx, row := range relatedRows {
			categoryTotals[idx].Total = domain.DollarAmount{
				Dollars: int(row.TotalDollars),
				Cents:   int(row.TotalCents),
			}
			categoryTotals[idx].Total.Normalize()

			if row.ExpenseCategoryPkid.Valid {
				categoryTotals[idx].Category = domain.ExpenseCategoryMetadata{
					PK:          row.ExpenseCategoryPkid.Int64,
					Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
					Name:        row.ExpenseCategoryName.String,
					Description: row.ExpenseCategoryDescription.String,
					Color:       row.ExpenseCategoryColor.String,
				}
			}
		}

		totals = append(totals, domain.UserCategoryTotals{
			User:       *user,
			Categories: categoryTotals,
		})
	}

	return totals
}
