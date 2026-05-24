package domain

type UID string

type AppUser struct {
	PK         int64
	UID        UID    `json:"uid"`
	FamilyName string `json:"familyName"`
	GivenName  string `json:"givenName"`
}
