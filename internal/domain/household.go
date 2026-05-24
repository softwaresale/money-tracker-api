package domain

import "github.com/maruel/ksid"

type HouseholdMetadata struct {
	Guid ksid.ID `json:"guid"`
	Name string  `json:"name"`
}
