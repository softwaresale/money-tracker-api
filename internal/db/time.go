package db

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func timeToDbTime(t time.Time) pgtype.Date {
	return pgtype.Date{
		Time:             t,
		InfinityModifier: 0,
		Valid:            true,
	}
}

func optTimeToDbTime(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{
			Valid: false,
		}
	}

	return pgtype.Date{
		Time:  *t,
		Valid: true,
	}
}

func dbTimeToTime(dbt pgtype.Date) time.Time {
	if !dbt.Valid {
		panic("got invalid time when valid date expected")
	}

	return dbt.Time
}

func dbTimeToTimeOpt(dbt pgtype.Date) *time.Time {
	if !dbt.Valid {
		return nil
	}

	return &dbt.Time
}
