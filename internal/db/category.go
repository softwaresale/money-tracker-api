package db

import (
	"context"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseCategoryGetAllByHouseholdGuid(ctx context.Context, querier dbgen.Querier, householdGUID ksid.ID) ([]domain.ExpenseCategoryMetadata, error) {
	rows, err := querier.ExpenseCategoryGetAllForHouseholdByGuid(ctx, ksidGuidToDbGuid(householdGUID))
	if err != nil {
		return nil, err
	}

	entities := make([]domain.ExpenseCategoryMetadata, len(rows))
	for idx := range rows {
		expenseCategoryEntityToDomain(&entities[idx], &rows[idx])
	}

	return entities, nil
}

func ExpenseCategoryCreateWithHouseholdGuid(ctx context.Context, querier dbgen.Querier, householdGUID ksid.ID, dto domain.ExpenseCategoryCreateDTO) (*domain.ExpenseCategoryMetadata, error) {

	guid := ksid.NewID()

	pkid, err := querier.ExpenseCategoryCreate(ctx, dbgen.ExpenseCategoryCreateParams{
		Guid:          ksidGuidToDbGuid(guid),
		HouseholdGuid: ksidGuidToDbGuid(householdGUID),
		Name:          dto.Name,
		Description:   dto.Description,
		Color:         dto.Color,
	})
	if err != nil {
		return nil, err
	}

	return &domain.ExpenseCategoryMetadata{
		PK:          pkid,
		Guid:        guid,
		Name:        dto.Name,
		Description: dto.Description,
		Color:       dto.Color,
	}, nil
}

func ExpenseCategoryGetByGuid(ctx context.Context, querier dbgen.Querier, categoryGUID ksid.ID) (*domain.ExpenseCategoryMetadata, error) {
	row, err := querier.ExpenseCategorygetByGuid(ctx, ksidGuidToDbGuid(categoryGUID))
	if err != nil {
		return nil, err
	}

	return expenseCategoryEntityToDomain(nil, &row), nil
}

func expenseCategoryEntityToDomain(d *domain.ExpenseCategoryMetadata, row *dbgen.ExpenseCategory) *domain.ExpenseCategoryMetadata {
	if d == nil {
		d = new(domain.ExpenseCategoryMetadata)
	}

	d.PK = row.Pkid
	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.Name = row.Name
	d.Description = row.Description
	d.Color = row.Color

	return d
}
