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

// CreateFixedExpenseForHousehold implements [api.StrictServerInterface].
func (a *ApiImpl) CreateFixedExpenseForHousehold(ctx context.Context, request api.CreateFixedExpenseForHouseholdRequestObject) (api.CreateFixedExpenseForHouseholdResponseObject, error) {

	householdGUID, err := ksid.Parse(request.HouseholdGuid)
	if err != nil {
		return api.CreateFixedExpenseForHousehold400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	categoryGUID, err := ksid.Parse(request.Body.CategoryGuid)
	if err != nil {
		return api.CreateFixedExpenseForHousehold400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	dto := domain.FixedExpenseCreateDTO{
		Description:      request.Body.Description,
		DefaultPaidByUID: domain.UID(request.Body.DefaultPaidByUID),
		Amount: domain.DollarAmount{
			Dollars: request.Body.Amount.Dollars,
			Cents:   request.Body.Amount.Cents,
		},
		CategoryGUID: categoryGUID,
	}

	fixedExpenseMetadata, err := service.FixedExpenseCreateWithHouseholdGUID(ctx, a.db, householdGUID, dto)
	if err != nil {
		return api.CreateFixedExpenseForHousehold500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var response api.FixedExpenseMetadata
	fixedExpenseMetadataDomainToApi(&response, fixedExpenseMetadata)

	return api.CreateFixedExpenseForHousehold200JSONResponse(response), nil
}

// GetFixedExpensesForHousehold implements [api.StrictServerInterface].
func (a *ApiImpl) GetFixedExpensesForHousehold(ctx context.Context, request api.GetFixedExpensesForHouseholdRequestObject) (api.GetFixedExpensesForHouseholdResponseObject, error) {

	householdGUID, err := ksid.Parse(request.HouseholdGuid)
	if err != nil {
		return api.GetFixedExpensesForHousehold400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	fixedExpenses, err := service.FixedExpenseGetAllByHouseholdGUID(ctx, a.db, householdGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetFixedExpensesForHousehold404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   err.Error(),
					Err:     "Household not found",
					Message: fmt.Sprintf("household with guid %s not found", householdGUID.String()),
				},
			}, nil
		}

		return api.GetFixedExpensesForHousehold500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	response := make([]api.FixedExpense, len(fixedExpenses))

	for idx := range fixedExpenses {
		fixedExpenseDomainToApi(&response[idx], &fixedExpenses[idx])
	}

	return api.GetFixedExpensesForHousehold200JSONResponse(response), nil
}
