package domain

import "github.com/maruel/ksid"

type ExpenseCategory struct {
	Guid        ksid.ID `json:"guid"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Color       string  `json:"color"`
}
