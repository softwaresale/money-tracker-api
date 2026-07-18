package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/maruel/ksid"
	"github.com/rs/zerolog/log"
	"github.com/softwaresale/money-tracker-api/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/ops"
)

const ENV_DB_URL = "DATABASE_URL"

var setupPath string

func init() {
	flag.StringVar(&setupPath, "input", "", "path to input file containing setup details")
}

func main() {

	var err error

	if err = godotenv.Load(); err != nil {
		log.Info().Msg("failed to load .env, using default system environment")
	}

	flag.Parse()

	if setupPath == "" {
		log.Fatal().Msg("setup path must be provided")
	}

	dbURL, err := url.Parse(os.Getenv(ENV_DB_URL))
	if err != nil {
		log.Fatal().Err(err).Msg("invalid db url")
	}

	// migrate the database
	if err = db.Migrate(context.Background(), dbURL); err != nil {
		log.Fatal().Err(err).Msg("failed to initialize database")
	}

	config, err := pgxpool.ParseConfig(os.Getenv(ENV_DB_URL))
	if err != nil {
		log.Fatal().Err(err).Msg("failed to parse db config")
	}

	conn, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to DB")
	}

	var setupModel SetupModel

	setupBytes, err := os.ReadFile(setupPath)
	if err != nil {
		log.Fatal().Err(err).Str("setupPath", setupPath).Msg("failed to read setup data")
	}

	if err = json.Unmarshal(setupBytes, &setupModel); err != nil {
		log.Fatal().Err(err).Msg("failed to unmarshal setup data")
	}

	// run setup options here
	ctx := context.Background()
	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to begin setup transaction")
	}
	defer txn.Rollback(ctx)

	queries := dbgen.New(txn)

	householdGUID := ksid.NewID()

	household, err := queries.HouseholdCreate(ctx, dbgen.HouseholdCreateParams{
		Guid: int64(householdGUID),
		Name: setupModel.Household.Name,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create household")
	}

	for _, member := range setupModel.Members {

		userPKID, err := queries.AppUserCreate(ctx, dbgen.AppUserCreateParams{
			Uid:        string(member.AppUser.UID),
			FamilyName: member.AppUser.FamilyName,
			GivenName:  member.AppUser.GivenName,
		})
		if err != nil {
			log.Fatal().Err(err).Stringer("uid", member.AppUser.UID).Msg("failed to create user")
		}

		err = queries.HouseholdMemberCreate(ctx, dbgen.HouseholdMemberCreateParams{
			HouseholdPkid: household.Pkid,
			UserID:        member.UID.String(),
		})
		if err != nil {
			log.Fatal().Err(err).Stringer("uid", member.UID).Msg("failed to add user ass member to household")
		}

		percentageStr := fmt.Sprintf("%.2f", member.DefaultPercentage)

		var percentage pgtype.Numeric
		if err = percentage.Scan(percentageStr); err != nil {
			log.Fatal().Err(err).Stringer("uid", member.UID).Str("percentageStr", percentageStr).Float32("percentage", member.DefaultPercentage).Msg("failed to parse percentage string")
		}

		_, err = queries.DefaultPercentageCreateWithHouseholdPKID(ctx, dbgen.DefaultPercentageCreateWithHouseholdPKIDParams{
			HouseholdPkid: household.Pkid,
			UserPkid:      userPKID,
			Percentage:    percentage,
		})
		if err != nil {
			log.Fatal().Err(err).Stringer("uid", member.UID).Str("percentageStr", percentageStr).Msg("failed to create default percentage for user")
		}
	}

	_, err = ops.ExpenseWindowCreateForHouseholdPK(ctx, queries, household.Pkid)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create expense window for household")
	}

	if err = txn.Commit(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to commit transaction")
	}
}
