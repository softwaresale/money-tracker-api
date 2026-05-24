package apiimpl

import (
	"context"

	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/auth0"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/service"
)

// GetHouseholdsForUser implements [api.StrictServerInterface].
func (a *ApiImpl) GetHouseholdsForUser(ctx context.Context, request api.GetHouseholdsForUserRequestObject) (api.GetHouseholdsForUserResponseObject, error) {
	user, err := auth0.GetAuthUserID(ctx)
	if err != nil {
		return nil, err
	}

	metadata, err := service.HouseholdGetAllForUser(ctx, a.db, user)
	if err != nil {
		return api.GetHouseholdsForUser500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	output := make([]api.HouseholdMetadata, len(metadata))
	for idx := range metadata {
		householdMetadataToApi(&output[idx], &metadata[idx])
	}

	return api.GetHouseholdsForUser200JSONResponse(output), nil
}

// HouseholdCreate implements [api.StrictServerInterface].
func (a *ApiImpl) HouseholdCreate(ctx context.Context, request api.HouseholdCreateRequestObject) (api.HouseholdCreateResponseObject, error) {

	household := domain.HouseholdMetadata{
		Name: request.Body.Name,
	}

	created, err := service.HouseholdCreate(ctx, a.db, household)
	if err != nil {
		return api.HouseholdCreate500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var output api.HouseholdMetadata
	householdMetadataToApi(&output, created)

	return api.HouseholdCreate200JSONResponse(output), nil
}

func householdMetadataToApi(a *api.HouseholdMetadata, d *domain.HouseholdMetadata) *api.HouseholdMetadata {
	if a == nil {
		a = new(api.HouseholdMetadata)
	}

	a.Guid = int(d.Guid)
	a.Name = d.Name

	return a
}
