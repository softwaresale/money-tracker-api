package domain

import (
	"time"

	"github.com/maruel/ksid"
)

type DollarAmount struct {
	Dollars int `json:"dollars"`
	Cents   int `json:"cents"`
}

func (d *DollarAmount) Normalize() {
	centDollars := d.Cents / 100
	d.Dollars += centDollars
	d.Cents = d.Cents % 100
}

type VariableExpenseMetadata struct {
	PK          int64
	Guid        ksid.ID      `json:"guid"`
	PaidOn      time.Time    `json:"paidOn"`
	Description string       `json:"description"`
	Amount      DollarAmount `json:"amount"`
}

type VariableExpense struct {
	VariableExpenseMetadata
	Category  ExpenseCategoryMetadata `json:"category"`
	CreatedBy AppUser                 `json:"createdBy"`
}

type FixedExpenseMetadata struct {
	PK          int64
	Guid        ksid.ID      `json:"guid"`
	Description string       `json:"description"`
	Amount      DollarAmount `json:"amount"`
}

type FixedExpense struct {
	FixedExpenseMetadata
	DefaultPaidBy AppUser
	Category      ExpenseCategoryMetadata
}

type FixedExpenseInstance struct {
	FixedExpenseMetadata
	Category ExpenseCategoryMetadata `json:"category"`
	PaidBy   AppUser                 `json:"paidBy"`
}

type VariableExpenseCreateDTO struct {
	Description  string
	PaidByUID    UID
	Amount       DollarAmount
	PaidOn       time.Time
	CategoryGUID *ksid.ID
}

type FixedExpenseCreateDTO struct {
	Description      string
	DefaultPaidByUID UID
	Amount           DollarAmount
	CategoryGUID     ksid.ID
}
