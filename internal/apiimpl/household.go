package apiimpl

import (
	"context"
	"errors"
	"fmt"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/auth"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/service"
)

// GetHouseholdsForUser implements [api.StrictServerInterface].
func (a *ApiImpl) GetHouseholdsForUser(ctx context.Context, request api.GetHouseholdsForUserRequestObject) (api.GetHouseholdsForUserResponseObject, error) {
	user := auth.GetUserID(ctx)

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
func (a *ApiImpl) CreateHousehold(ctx context.Context, request api.CreateHouseholdRequestObject) (api.CreateHouseholdResponseObject, error) {

	household := domain.HouseholdMetadata{
		Name: request.Body.Name,
	}

	created, err := service.HouseholdCreate(ctx, a.db, household)
	if err != nil {
		return api.CreateHousehold500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var output api.HouseholdMetadata
	householdMetadataToApi(&output, created)

	return api.CreateHousehold200JSONResponse(output), nil
}

func (a *ApiImpl) GetHouseholdByGUID(ctx context.Context, request api.GetHouseholdByGUIDRequestObject) (api.GetHouseholdByGUIDResponseObject, error) {

	householdGuid, err := ksid.Parse(request.HouseholdGuid)
	if err != nil {
		return api.GetHouseholdByGUID400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	household, err := service.HouseholdGetByGuid(ctx, a.db, householdGuid)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetHouseholdByGUID404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("household %s was not found", householdGuid),
				},
			}, nil
		}

		return api.GetHouseholdByGUID500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var householdMetadata api.Household
	householdToHouseholdApi(&householdMetadata, household)

	return api.GetHouseholdByGUID200JSONResponse(householdMetadata), nil
}
