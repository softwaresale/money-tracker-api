package apiimpl

import (
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
)

func errToInternalServerErr(err error) api.InternalServerErrorJSONResponse {

	if apiErr, ok := err.(*apperr.AppError); ok {
		return api.InternalServerErrorJSONResponse{
			Cause:   apiErr.CauseMsg(),
			Err:     apiErr.Code.Error(),
			Message: apiErr.Msg,
		}
	}

	if code, ok := err.(apperr.Code); ok {
		return api.InternalServerErrorJSONResponse{
			Cause:   "",
			Err:     code.Error(),
			Message: "",
		}
	}

	return api.InternalServerErrorJSONResponse{
		Cause:   "",
		Err:     err.Error(),
		Message: "",
	}
}

func errToBadRequestError(err error) api.BadRequestErrorJSONResponse {

	if apiErr, ok := err.(*apperr.AppError); ok {
		return api.BadRequestErrorJSONResponse{
			Cause:   apiErr.CauseMsg(),
			Err:     apiErr.Code.Error(),
			Message: apiErr.Msg,
		}
	}

	if code, ok := err.(apperr.Code); ok {
		return api.BadRequestErrorJSONResponse{
			Cause:   "",
			Err:     code.Error(),
			Message: "",
		}
	}

	return api.BadRequestErrorJSONResponse{
		Cause:   "",
		Err:     err.Error(),
		Message: "",
	}
}
