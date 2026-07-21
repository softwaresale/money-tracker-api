package apiimpl

import (
	"context"
	"errors"
	"fmt"

	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/service"
)

// GetWindowSettlementData implements [api.StrictServerInterface].
func (a *ApiImpl) GetWindowSettlementData(ctx context.Context, request api.GetWindowSettlementDataRequestObject) (api.GetWindowSettlementDataResponseObject, error) {

	windowGUID, err := ksid.Parse(request.WindowGuid)
	if err != nil {
		return api.GetWindowSettlementData400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	settleData, err := service.WindowSettleGetData(ctx, a.db, windowGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetWindowSettlementData404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("window %s not found", windowGUID),
				},
			}, nil
		}

		return api.GetWindowSettlementData500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	// TODO convert settle data
	var result api.WindowSettle
	windowSettleDomainToApi(&result, settleData)

	return api.GetWindowSettlementData200JSONResponse(result), nil
}

// SettleWindowAndCreateNew implements [api.StrictServerInterface].
func (a *ApiImpl) SettleWindowAndCreateNew(ctx context.Context, request api.SettleWindowAndCreateNewRequestObject) (api.SettleWindowAndCreateNewResponseObject, error) {
	windowGUID, err := ksid.Parse(request.WindowGuid)
	if err != nil {
		return api.SettleWindowAndCreateNew400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	newlyCreatedWindow, err := service.WindowSettleCloseWindowAndBeginNew(ctx, a.db, windowGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.SettleWindowAndCreateNew404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("window %s not found", windowGUID),
				},
			}, nil
		}

		return api.SettleWindowAndCreateNew500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	// TODO convert settle data
	var result api.ExpenseWindowMetadata
	expenseWindowMetadataToApi(&result, newlyCreatedWindow)

	return api.SettleWindowAndCreateNew200JSONResponse(result), nil
}
