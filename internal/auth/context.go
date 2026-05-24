package auth

import (
	"context"

	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
)

func GetAuthContext(ctx context.Context) *oauth.IntrospectionContext {
	return authorization.Context[*oauth.IntrospectionContext](ctx)
}

func GetUserID(ctx context.Context) domain.UID {

	authCtx := GetAuthContext(ctx)
	uid := authCtx.UserID()
	return domain.UID(uid)
}
