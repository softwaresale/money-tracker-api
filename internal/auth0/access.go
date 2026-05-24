package auth0

import (
	"context"

	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/validator"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func GetAuthUserID(ctx context.Context) (domain.UID, error) {
	tokenClaims := ctx.Value(jwtmiddleware.ContextKey{}).(*validator.ValidatedClaims)
	if tokenClaims == nil {
		return "", apperr.CodeMissingAuthCtx
	}

	subject := tokenClaims.RegisteredClaims.Subject
	if subject == "" {
		return "", apperr.CodeMissingSubject
	}

	return domain.UID(subject), nil
}
