package apperr

type Code int

const (
	CodeOther Code = iota
	CodeNotFound
	CodeBadDate
	CodeMissingAuthCtx
	CodeMissingSubject
	CodeBeginTx
	CodeCommitTx
	CodeDBError
)

func (c Code) Err() *AppError {
	return &AppError{
		Code:  c,
		Cause: nil,
		Msg:   "",
	}
}

func (c Code) CausedBy(err error) *AppError {
	return &AppError{
		Code:  c,
		Cause: err,
		Msg:   "",
	}
}

func (c Code) WithMsg(msg string) *AppError {
	return &AppError{
		Code:  c,
		Cause: nil,
		Msg:   msg,
	}
}

func (c Code) Error() string {
	return messages[c]
}

var messages = map[Code]string{
	CodeOther:          "generic app error",
	CodeNotFound:       "record not found",
	CodeBadDate:        "bad date from DB",
	CodeMissingAuthCtx: "auth is missing from context",
	CodeMissingSubject: "token claims are missing subject",
	CodeBeginTx:        "failed to begin transaction",
	CodeCommitTx:       "failed to commit transaction",
	CodeDBError:        "generic database error",
}
