package apiimpl

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/softwaresale/money-tracker-api/api"
)

type ApiImpl struct {
	db *pgxpool.Pool
}

var _ api.StrictServerInterface = (*ApiImpl)(nil)

func New(db *pgxpool.Pool) *ApiImpl {
	return &ApiImpl{
		db: db,
	}
}
