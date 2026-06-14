package apiimpl

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/softwaresale/money-tracker-api/api"
)

type ApiImpl struct {
	db *pgxpool.Pool
}

// CreateFixedExpenseForHousehold implements [api.StrictServerInterface].
func (a *ApiImpl) CreateFixedExpenseForHousehold(ctx context.Context, request api.CreateFixedExpenseForHouseholdRequestObject) (api.CreateFixedExpenseForHouseholdResponseObject, error) {
	panic("unimplemented")
}

var _ api.StrictServerInterface = (*ApiImpl)(nil)

func New(db *pgxpool.Pool) *ApiImpl {
	return &ApiImpl{
		db: db,
	}
}
