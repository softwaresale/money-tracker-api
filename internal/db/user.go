package db

import (
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func appUserEntityToDomain(d *domain.AppUser, row *dbgen.AppUser) *domain.AppUser {
	if d == nil {
		d = new(domain.AppUser)
	}

	d.PK = row.Pkid
	d.UID = domain.UID(row.Uid)
	d.FamilyName = row.FamilyName
	d.GivenName = row.GivenName

	return d
}
