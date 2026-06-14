package ops

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func HouseholdGetMetadataByGuid(ctx context.Context, queries dbgen.Querier, guid ksid.ID) (*domain.HouseholdMetadata, error) {
	metadata, err := db.HouseholdGetByGuid(ctx, queries, guid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.CodeNotFound.CausedBy(err)
		}

		return nil, apperr.CodeDBError.CausedBy(err)
	}

	return metadata, nil
}
