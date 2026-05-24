package main

import (
	"context"
	"net/http"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/db"
	"github.com/softwaresale/money-tracker-api/internal/apiimpl"
	"github.com/softwaresale/money-tracker-api/internal/auth0"
)

const ENV_DB_URL = "DB_URL"

func main() {

	var err error

	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	if err = godotenv.Load(); err != nil {
		log.Info().Msg("failed to load .env, using default system environment")
	}

	dbURL, err := url.Parse(os.Getenv(ENV_DB_URL))
	if err != nil {
		log.Fatal().Err(err).Msg("invalid db url")
	}

	// migrate the database
	if err = db.Migrate(context.Background(), dbURL); err != nil {
		log.Fatal().Err(err).Msg("failed to initialize database")
	}

	// now that the database is setup, we can connect
	config, err := pgxpool.ParseConfig(os.Getenv(ENV_DB_URL))
	if err != nil {
		log.Fatal().Err(err).Msg("invalid db conn str")
	}

	dbConn, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	apiImpl := apiimpl.New(dbConn)

	serverInterface := api.NewStrictHandler(apiImpl, nil)

	srv := http.NewServeMux()

	options := api.StdHTTPServerOptions{
		BaseRouter: srv,
		Middlewares: []api.MiddlewareFunc{
			auth0.EnsureValidToken(),
		},
	}
	handler := api.HandlerWithOptions(serverInterface, options)

	s := &http.Server{
		Handler: handler,
		Addr:    "0.0.0.0:8080",
	}

	err = s.ListenAndServe()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to start server")
	}
}
