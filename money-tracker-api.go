package main

import (
	"context"
	"flag"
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
	"github.com/softwaresale/money-tracker-api/internal/auth"
	"github.com/softwaresale/money-tracker-api/internal/logging"
)

const ENV_DB_URL = "DATABASE_URL"

var debug bool

func init() {
	flag.BoolVar(&debug, "debug", false, "if set, enable debug logging")
}

func main() {

	flag.Parse()

	var err error

	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out: os.Stderr,
	})

	if err = godotenv.Load(); err != nil {
		log.Info().Msg("failed to load .env, using default system environment")
	}

	authMiddleware, err := auth.Init()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize authentication")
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
			authMiddleware.RequireAuthorization(),
			logging.HttpLoggingMiddleware(log.Logger),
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
