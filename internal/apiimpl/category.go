package apiimpl

import (
	"context"
	"errors"
	"fmt"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/service"
)

// CreateExpenseCategoryForHousehold implements [api.StrictServerInterface].
func (a *ApiImpl) CreateExpenseCategoryForHousehold(ctx context.Context, request api.CreateExpenseCategoryForHouseholdRequestObject) (api.CreateExpenseCategoryForHouseholdResponseObject, error) {

	householdGUID, err := ksid.Parse(request.HouseholdGuid)
	if err != nil {
		return api.CreateExpenseCategoryForHousehold400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	dto := domain.ExpenseCategoryCreateDTO{
		Name:        request.Body.Name,
		Description: request.Body.Description,
		Color:       request.Body.Color,
	}

	category, err := service.ExpenseCategoryCreate(ctx, a.db, householdGUID, dto)
	if err != nil {
		return api.CreateExpenseCategoryForHousehold500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var response api.ExpenseCategoryMetadata
	expenseCategoryMetadataDomainToApi(&response, category)

	return api.CreateExpenseCategoryForHousehold200JSONResponse(response), nil
}

// GetExpenseCategoriesForHousehold implements [api.StrictServerInterface].
func (a *ApiImpl) GetExpenseCategoriesForHousehold(ctx context.Context, request api.GetExpenseCategoriesForHouseholdRequestObject) (api.GetExpenseCategoriesForHouseholdResponseObject, error) {

	householdGUID, err := ksid.Parse(request.HouseholdGuid)
	if err != nil {
		return api.GetExpenseCategoriesForHousehold400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	categories, err := service.ExpenseCategoryGetAllByHouseholdGUID(ctx, a.db, householdGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetExpenseCategoriesForHousehold404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     "Household not found",
					Message: fmt.Sprintf("household %s not found", request.HouseholdGuid),
				},
			}, nil
		}

		return api.GetExpenseCategoriesForHousehold500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	apiCategories := make([]api.ExpenseCategoryMetadata, len(categories))
	for idx := range categories {
		expenseCategoryMetadataDomainToApi(&apiCategories[idx], &categories[idx])
	}

	return api.GetExpenseCategoriesForHousehold200JSONResponse(apiCategories), nil
}

// GetExpenseCategoryById implements [api.StrictServerInterface].
func (a *ApiImpl) GetExpenseCategoryById(ctx context.Context, request api.GetExpenseCategoryByIdRequestObject) (api.GetExpenseCategoryByIdResponseObject, error) {
	categoryGUID, err := ksid.Parse(request.ExpenseCategoryGuid)
	if err != nil {
		return api.GetExpenseCategoryById400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	category, err := service.ExpenseCategoryGetByGUID(ctx, a.db, categoryGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetExpenseCategoryById404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   err.Error(),
					Err:     "Expense category not found",
					Message: fmt.Sprintf("category with guid %s not found", categoryGUID.String()),
				},
			}, nil
		}

		return api.GetExpenseCategoryById500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var response api.ExpenseCategory
	expenseCategoryDomainToApi(&response, category)

	return api.GetExpenseCategoryById200JSONResponse(response), nil
}
