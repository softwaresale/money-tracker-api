package domain

import "github.com/maruel/ksid"

type ExpenseCategoryMetadata struct {
	PK          int64
	Guid        ksid.ID `json:"guid"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Color       string  `json:"color"`
}

type ExpenseCategory struct {
	ExpenseCategoryMetadata
}

type ExpenseCategoryCreateDTO struct {
	Name        string
	Description string
	Color       string
}
