package domain

type UID string

func (u UID) String() string {
	return string(u)
}

type AppUser struct {
	PK         int64
	UID        UID    `json:"uid"`
	FamilyName string `json:"familyName"`
	GivenName  string `json:"givenName"`
}
