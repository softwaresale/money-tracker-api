package domain

type UID string

type AppUser struct {
	UID        UID    `json:"uid"`
	FamilyName string `json:"familyName"`
	GivenName  string `json:"givenName"`
}
