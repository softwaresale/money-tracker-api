package db

import "github.com/maruel/ksid"

func dbGuidToKsidGuid(db int64) ksid.ID {
	return ksid.ID(db)
}

func ksidGuidToDbGuid(id ksid.ID) int64 {
	return int64(id)
}
