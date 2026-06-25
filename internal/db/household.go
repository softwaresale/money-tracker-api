package db

import (
	"context"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func HouseholdCreate(ctx context.Context, querier dbgen.Querier, household domain.HouseholdMetadata) (*domain.HouseholdMetadata, error) {

	guid := ksid.NewID()

	createdHousehold, err := querier.HouseholdCreate(ctx, dbgen.HouseholdCreateParams{
		Guid: ksidGuidToDbGuid(guid),
		Name: household.Name,
	})
	if err != nil {
		return nil, err
	}

	return householdEntityToDomain(nil, &createdHousehold), nil
}

func HouseholdMemberCreate(ctx context.Context, querier dbgen.Querier, userID domain.UID, householdPkid int64) error {
	return querier.HouseholdMemberCreate(ctx, dbgen.HouseholdMemberCreateParams{
		HouseholdPkid: householdPkid,
		UserID:        string(userID),
	})
}

func HouseholdUpdate(ctx context.Context, querier dbgen.Querier, guid ksid.ID, household domain.HouseholdMetadata) error {

	err := querier.HouseholdUpdateByGuid(ctx, dbgen.HouseholdUpdateByGuidParams{
		Name: household.Name,
		Guid: ksidGuidToDbGuid(guid),
	})
	if err != nil {
		return err
	}

	return nil
}

func HouseholdGetByGuid(ctx context.Context, querier dbgen.Querier, guid ksid.ID) (*domain.HouseholdMetadata, error) {
	record, err := querier.HouseholdGetByGuid(ctx, int64(guid))
	if err != nil {
		return nil, err
	}

	return householdEntityToDomain(nil, &record), nil
}

func HouseholdGetAllByUserID(ctx context.Context, querier dbgen.Querier, uid domain.UID) ([]domain.HouseholdMetadata, error) {
	rows, err := querier.HouseholdGetAllByUserID(ctx, string(uid))
	if err != nil {
		return nil, err
	}

	households := make([]domain.HouseholdMetadata, len(rows))
	for idx := range rows {
		householdEntityToDomain(&households[idx], &rows[idx])
	}

	return households, nil
}

func HouseholdGetMembersByGuid(ctx context.Context, querier dbgen.Querier, householdGUID ksid.ID) ([]domain.AppUser, error) {
	rows, err := querier.HouseholdGetAllMembersByHouseholdGuid(ctx, ksidGuidToDbGuid(householdGUID))
	if err != nil {
		return nil, err
	}

	members := make([]domain.AppUser, len(rows))
	for idx := range rows {
		appUserEntityToDomain(&members[idx], &rows[idx])
	}

	return members, nil
}

func householdEntityToDomain(d *domain.HouseholdMetadata, row *dbgen.Household) *domain.HouseholdMetadata {
	if d == nil {
		d = new(domain.HouseholdMetadata)
	}

	d.PK = row.Pkid
	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.Name = row.Name

	return d
}
