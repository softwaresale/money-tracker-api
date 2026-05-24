package auth

import (
	"context"
	"os"

	"github.com/rs/zerolog/log"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/http/middleware"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

func Init() (*middleware.Interceptor[*oauth.IntrospectionContext], error) {

	ctx := context.Background()

	domain := os.Getenv("AUTH_DOMAIN")
	clientID := os.Getenv("CLIENT_ID")

	authZ, err := authorization.New(ctx, zitadel.New(domain), oauth.DefaultJWTAuthorization(clientID))
	if err != nil {
		log.Err(err).Msg("failed to create authorization")
		return nil, err
	}

	mw := middleware.New(authZ)

	return mw, nil
}
