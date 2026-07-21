package apiimpl

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/service"
)

// CreateVariableExpense implements [api.StrictServerInterface].
func (a *ApiImpl) CreateVariableExpense(ctx context.Context, request api.CreateVariableExpenseRequestObject) (api.CreateVariableExpenseResponseObject, error) {

	if request.Body == nil {
		return api.CreateVariableExpense400JSONResponse{
			BadRequestErrorJSONResponse: api.BadRequestErrorJSONResponse{
				Cause:   "",
				Err:     "body required",
				Message: "",
			},
		}, nil
	}

	windowGuid, err := ksid.Parse(request.WindowGuid)
	if err != nil {
		return api.CreateVariableExpense400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	var categoryGuidOpt *ksid.ID = nil

	if len(request.Body.CategoryGuid) > 0 {
		categoryGuid, err := ksid.Parse(request.Body.CategoryGuid)
		if err != nil {
			return api.CreateVariableExpense400JSONResponse{
				BadRequestErrorJSONResponse: errToBadRequestError(err),
			}, nil
		}

		categoryGuidOpt = &categoryGuid
	}

	paidOnTime, err := time.Parse(time.RFC3339Nano, request.Body.PaidOn)
	if err != nil {
		return api.CreateVariableExpense400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	dto := domain.VariableExpenseCreateDTO{
		Description: request.Body.Description,
		PaidByUID:   domain.UID(request.Body.PaidByUserID),
		Amount: domain.DollarAmount{
			Dollars: request.Body.Amount.Dollars,
			Cents:   request.Body.Amount.Cents,
		},
		PaidOn:       paidOnTime,
		CategoryGUID: categoryGuidOpt,
	}

	expense, err := service.VariableExpenseCreateWithWindowGUID(ctx, a.db, windowGuid, dto)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.CreateVariableExpense404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("window %s not found", windowGuid),
				},
			}, nil
		}

		return api.CreateVariableExpense500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var result api.VariableExpense
	variableExpenseDomainToApi(&result, expense)

	return api.CreateVariableExpense200JSONResponse(result), nil
}

// DeleteVariableExpenseByGUID implements [api.StrictServerInterface].
func (a *ApiImpl) DeleteVariableExpenseByGUID(ctx context.Context, request api.DeleteVariableExpenseByGUIDRequestObject) (api.DeleteVariableExpenseByGUIDResponseObject, error) {

	expenseGUID, err := ksid.Parse(request.ExpenseGuid)
	if err != nil {
		return api.DeleteVariableExpenseByGUID400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	err = service.VariableExpenseDeleteByGUID(ctx, a.db, expenseGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.DeleteVariableExpenseByGUID404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("expense %s not found", expenseGUID),
				},
			}, nil
		}

		return api.DeleteVariableExpenseByGUID500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	return api.DeleteVariableExpenseByGUID200Response{}, nil
}
