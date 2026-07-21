package db

import (
	"context"

	"github.com/maruel/ksid"
	"github.com/shopspring/decimal"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseCategoryPercentageGetByCategoryPKIDWithUser(ctx context.Context, querier dbgen.Querier, categoryPKID int64) ([]domain.ExpenseCategoryPercentage, error) {

	rows, err := querier.ExpenseCategoryPercentageGetByCategoryPKIDWithUser(ctx, categoryPKID)
	if err != nil {
		return nil, err
	}

	percentages := make([]domain.ExpenseCategoryPercentage, len(rows))

	for idx := range rows {
		appUserEntityToDomain(&percentages[idx].User, &rows[idx].AppUser)
		percentage, _ := rows[idx].ExpenseCategoryPercentage.Percentage.Float64()
		percentages[idx].Percentage = float32(percentage)
	}

	return percentages, nil
}

func ExpenseCategoryPercentageCreateWithCategoryGUID(ctx context.Context, querier dbgen.Querier, categoryGUID ksid.ID, dto domain.ExpenseCategoryPercentageCreateDTO) error {

	percentage := floatToNumeric(dto.Percentage)

	_, err := querier.ExpenseCategoryPercentageCreateWithCategoryGUID(ctx, dbgen.ExpenseCategoryPercentageCreateWithCategoryGUIDParams{
		CategoryGuid: ksidGuidToDbGuid(categoryGUID),
		UserID:       string(dto.UID),
		Percentage:   percentage,
	})
	if err != nil {
		return err
	}

	return nil
}

func ExpenseCategoryPercentageUpdatePercentageByUIDAndCategoryGUID(ctx context.Context, querier dbgen.Querier, categoryGUID ksid.ID, dto domain.ExpenseCategoryPercentageUpdateDTO) error {

	percentage := floatToNumeric(dto.Percentage)

	err := querier.ExpenseCategoryUpdatePercentageByUIDAndCategoryGUID(ctx, dbgen.ExpenseCategoryUpdatePercentageByUIDAndCategoryGUIDParams{
		Percentage:   percentage,
		UserID:       string(dto.UID),
		CategoryGuid: ksidGuidToDbGuid(categoryGUID),
	})
	if err != nil {
		return err
	}

	return nil
}

func ExpenseCategoryPercentageCreateDefaultPercentagesByCategoryPKID(ctx context.Context, querier dbgen.Querier, categoryPKID int64) error {
	return querier.ExpenseCategoryPercentageCreateDefaultByCategoryPKID(ctx, categoryPKID)
}

func floatToNumeric(v float32) decimal.Decimal {
	return decimal.NewFromFloat32(v)
}
