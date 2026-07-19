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

// GetWindowByGuid implements [api.StrictServerInterface].
func (a *ApiImpl) GetWindowByGuid(ctx context.Context, request api.GetWindowByGuidRequestObject) (api.GetWindowByGuidResponseObject, error) {

	windowGUID, err := ksid.Parse(request.WindowGuid)
	if err != nil {
		return api.GetWindowByGuid400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	window, err := service.ExpenseWindowGetByGuid(ctx, a.db, windowGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetWindowByGuid404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("window %s not found", windowGUID),
				},
			}, nil
		}

		return api.GetWindowByGuid500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var result api.ExpenseWindow
	expenseWindowDomainToApi(&result, window)

	return api.GetWindowByGuid200JSONResponse(result), nil
}

// GetWindowSummaryByGuid implements [api.StrictServerInterface].
func (a *ApiImpl) GetWindowSummaryByGuid(ctx context.Context, request api.GetWindowSummaryByGuidRequestObject) (api.GetWindowSummaryByGuidResponseObject, error) {
	windowGUID, err := ksid.Parse(request.WindowGuid)
	if err != nil {
		return api.GetWindowSummaryByGuid400JSONResponse{
			BadRequestErrorJSONResponse: errToBadRequestError(err),
		}, nil
	}

	summary, err := service.ExpenseWindowSummaryGetByWindowGUID(ctx, a.db, windowGUID)
	if err != nil {
		if errors.Is(err, apperr.CodeNotFound) {
			return api.GetWindowSummaryByGuid404JSONResponse{
				NotFoundServerErrorJSONResponse: api.NotFoundServerErrorJSONResponse{
					Cause:   "",
					Err:     err.Error(),
					Message: fmt.Sprintf("window %s does not exist", windowGUID),
				},
			}, nil
		}

		return api.GetWindowSummaryByGuid500JSONResponse{
			InternalServerErrorJSONResponse: errToInternalServerErr(err),
		}, nil
	}

	var response api.WindowSummary

	windowSummaryDomainToApi(&response, summary)

	return api.GetWindowSummaryByGuid200JSONResponse(response), nil
}
