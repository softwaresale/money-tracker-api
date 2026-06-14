package domain

import "github.com/maruel/ksid"

type HouseholdMetadata struct {
	PK             int64
	Guid           ksid.ID `json:"guid"`
	Name           string  `json:"name"`
	ActiveWindowID ksid.ID `json:"activeWindowID"`
}

type Household struct {
	HouseholdMetadata
	CurrentWindow ExpenseWindow
	RecentWindows []ExpenseWindowMetadata
}
