package db

import (
	"context"
	"embed"
	"net/url"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"
	"github.com/rs/zerolog/log"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrate(ctx context.Context, url *url.URL) error {

	dbm := dbmate.New(url)
	dbm.FS = migrationsFS
	dbm.MigrationsDir = []string{"migrations"}

	migrations, err := dbm.FindMigrations()
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		log.Debug().Str("version", migration.Version).Str("name", migration.FileName).Bool("applied", migration.Applied).Msg("found migration")
	}

	log.Debug().Msg("applying migrations...")
	err = dbm.CreateAndMigrate()
	if err != nil {
		log.Err(err).Msg("failed to apply migrations")
		return err
	}
	log.Info().Msg("successfully applied migrations")

	return nil
}
