package domain

import (
	"time"

	"github.com/maruel/ksid"
)

type DollarAmount struct {
	Dollars int `json:"dollars"`
	Cents   int `json:"cents"`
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
	Category  ExpenseCategory `json:"category"`
	CreatedBy AppUser         `json:"createdBy"`
}

type FixedExpenseMetadata struct {
	PK          int64
	Guid        ksid.ID      `json:"guid"`
	Description string       `json:"description"`
	Amount      DollarAmount `json:"amount"`
}

type FixedExpenseInstance struct {
	Expense FixedExpenseMetadata `json:"expense"`
	PaidBy  AppUser              `json:"paidBy"`
}
