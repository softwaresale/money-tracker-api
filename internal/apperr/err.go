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

func (e *AppError) Error() string {
	return e.Msg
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
