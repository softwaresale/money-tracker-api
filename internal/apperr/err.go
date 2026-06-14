package apperr

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type AppError struct {
	Code  Code
	Cause error
	Msg   string
}

func (e *AppError) WithMsg(msg string) *AppError {
	e.Msg = msg
	return e
}

func (e *AppError) CauseMsg() string {
	if e.Cause == nil {
		return ""
	}

	return e.Cause.Error()
}

func (e *AppError) Error() string {
	return e.Msg
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func (e *AppError) Is(target error) bool {
	// special case to check codes
	if code, ok := target.(Code); ok {
		return code == e.Code
	}

	if err, ok := target.(*AppError); ok {
		return err.Code == e.Code
	}

	return false
}

func New(msg string) *AppError {
	return &AppError{
		Cause: nil,
		Msg:   msg,
	}
}

func Of(err error) *AppError {
	if errors.Is(err, pgx.ErrNoRows) {
		return CodeNotFound.CausedBy(err)
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return CodeDBError.CausedBy(pgErr)
	}

	return &AppError{
		Code:  CodeOther,
		Cause: err,
		Msg:   "some error occurred",
	}
}
