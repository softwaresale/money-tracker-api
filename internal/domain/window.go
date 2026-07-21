package domain

import (
	"time"

	"github.com/maruel/ksid"
)

type ExpenseWindowMetadata struct {
	PK          int64
	Guid        ksid.ID `json:"guid"`
	HouseholdPK int64
	StartDate   time.Time  `json:"startDate"`
	PaidDate    *time.Time `json:"paidDate"`
}

func (w ExpenseWindowMetadata) IsPaid() bool {
	return w.PaidDate != nil
}

type ExpenseWindow struct {
	ExpenseWindowMetadata
	VariableExpenses []VariableExpense      `json:"variableExpenses"`
	FixedExpenses    []FixedExpenseInstance `json:"fixedExpenses"`
}
