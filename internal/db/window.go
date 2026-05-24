package db

import (
	"context"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseWindowCreate(ctx context.Context, querier dbgen.Querier, householdGuid ksid.ID, window domain.ExpenseWindowMetadata) (*domain.ExpenseWindowMetadata, error) {
	guid := ksid.NewID()

	err := querier.ExpenseWindowCreate(ctx, dbgen.ExpenseWindowCreateParams{
		Guid:          ksidGuidToDbGuid(guid),
		HouseholdGuid: ksidGuidToDbGuid(householdGuid),
		StartDate:     timeToDbTime(window.StartDate),
	})
	if err != nil {
		return nil, err
	}

	return &domain.ExpenseWindowMetadata{
		Guid:      guid,
		StartDate: window.StartDate,
		PaidDate:  nil,
	}, nil
}

func ExpenseWindowUpdate(ctx context.Context, querier dbgen.Querier, guid ksid.ID, window domain.ExpenseWindowMetadata) error {

	return querier.ExpenseWindowUpdate(ctx, dbgen.ExpenseWindowUpdateParams{
		PaidDate: optTimeToDbTime(window.PaidDate),
		Guid:     ksidGuidToDbGuid(guid),
	})
}

func ExpenseWindowGetAllByHouseholdGuid(ctx context.Context, querier dbgen.Querier, householdGuid ksid.ID) ([]domain.ExpenseWindowMetadata, error) {

	rows, err := querier.ExpenseWindowGetAllByHouseholdGuid(ctx, ksidGuidToDbGuid(householdGuid))
	if err != nil {
		return nil, err
	}

	metadata := make([]domain.ExpenseWindowMetadata, len(rows))
	for idx := range rows {
		expenseWindowEntityToDomain(&metadata[idx], &rows[idx])
	}

	return metadata, nil
}

func ExpenseWindowGetUnpaid(ctx context.Context, querier dbgen.Querier, householdGuid ksid.ID) (*domain.ExpenseWindowMetadata, error) {
	row, err := querier.ExpenseWindowGetByHouseholdGuidAndUnpaid(ctx, ksidGuidToDbGuid(householdGuid))
	if err != nil {
		return nil, err
	}

	return expenseWindowEntityToDomain(nil, &row), nil
}

func expenseWindowEntityToDomain(d *domain.ExpenseWindowMetadata, row *dbgen.ExpenseWindow) *domain.ExpenseWindowMetadata {
	if d == nil {
		d = new(domain.ExpenseWindowMetadata)
	}

	var err error

	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.StartDate, err = dbTimeToTime(row.StartDate)
	if err != nil {
		// idk, for now we should just panic
		panic(err)
	}
	d.PaidDate = dbTimeToTimeOpt(row.PaidDate)

	return d
}
