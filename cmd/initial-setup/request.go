package main

import "github.com/softwaresale/money-tracker-api/internal/domain"

type MemberSetup struct {
	domain.AppUser
	DefaultPercentage float32 `json:"defaultPercentage"`
}

type SetupModel struct {
	Household domain.HouseholdMetadata `json:"household"`
	Members   []MemberSetup            `json:"members"`
}
