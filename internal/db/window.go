package db

import (
	"context"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func ExpenseWindowCreateWithHouseholdGUID(ctx context.Context, querier dbgen.Querier, householdGuid ksid.ID, window domain.ExpenseWindowMetadata) (*domain.ExpenseWindowMetadata, error) {
	guid := ksid.NewID()

	created, err := querier.ExpenseWindowCreateWithHouseholdGuid(ctx, dbgen.ExpenseWindowCreateWithHouseholdGuidParams{
		Guid:          ksidGuidToDbGuid(guid),
		HouseholdGuid: ksidGuidToDbGuid(householdGuid),
		StartDate:     timeToDbTime(window.StartDate),
	})
	if err != nil {
		return nil, err
	}

	return expenseWindowEntityToDomain(nil, &created), nil
}

func ExpenseWindowCreateWithHouseholdPK(ctx context.Context, querier dbgen.Querier, householdPK int64, window domain.ExpenseWindowMetadata) (*domain.ExpenseWindowMetadata, error) {
	guid := ksid.NewID()

	created, err := querier.ExpenseWindowCreateWithHouseholdPK(ctx, dbgen.ExpenseWindowCreateWithHouseholdPKParams{
		Guid:          ksidGuidToDbGuid(guid),
		HouseholdPkid: householdPK,
		StartDate:     timeToDbTime(window.StartDate),
	})
	if err != nil {
		return nil, err
	}

	return expenseWindowEntityToDomain(nil, &created), nil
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

func ExpenseWindowGetUnpaidByHouseholdPKID(ctx context.Context, querier dbgen.Querier, householdPKID int64) (*domain.ExpenseWindowMetadata, error) {
	row, err := querier.ExpenseWindowGetByHouseholdPkidAndUnpaid(ctx, householdPKID)
	if err != nil {
		return nil, err
	}

	return expenseWindowEntityToDomain(nil, &row), nil
}

func ExpenseWindowGetByGUID(ctx context.Context, querier dbgen.Querier, windowGUID ksid.ID) (*domain.ExpenseWindowMetadata, error) {
	row, err := querier.ExpenseWindowGetByGUID(ctx, ksidGuidToDbGuid(windowGUID))
	if err != nil {
		return nil, err
	}

	return expenseWindowEntityToDomain(nil, &row), nil
}

func ExpenseWindowGetByHouseholdPKID(ctx context.Context, querier dbgen.Querier, householdPKID int64, windowCount int) ([]domain.ExpenseWindowMetadata, error) {
	rows, err := querier.ExpenseWindowGetAllByHouseholdPkid(ctx, dbgen.ExpenseWindowGetAllByHouseholdPkidParams{
		HouseholdPkid: householdPKID,
		MaxCount:      int32(windowCount),
	})
	if err != nil {
		return nil, err
	}

	entities := make([]domain.ExpenseWindowMetadata, len(rows))
	for idx := range rows {
		expenseWindowEntityToDomain(&entities[idx], &rows[idx])
	}

	return entities, nil
}

func ExpenseWindowInstantiateFixedExpenses(ctx context.Context, querier dbgen.Querier, householdPKID, windowPKID int64) error {
	return querier.FixedExpenseInstantiateForWindowPKAndHouseholdPK(ctx, dbgen.FixedExpenseInstantiateForWindowPKAndHouseholdPKParams{
		WindowPkid:    windowPKID,
		HouseholdPkid: householdPKID,
	})
}

func expenseWindowEntityToDomain(d *domain.ExpenseWindowMetadata, row *dbgen.ExpenseWindow) *domain.ExpenseWindowMetadata {
	if d == nil {
		d = new(domain.ExpenseWindowMetadata)
	}
	d.PK = row.Pkid
	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.HouseholdPK = row.HouseholdID
	d.StartDate = dbTimeToTime(row.StartDate)
	d.PaidDate = dbTimeToTimeOpt(row.PaidDate)

	return d
}
