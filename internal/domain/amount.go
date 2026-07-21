package domain

import (
	"github.com/shopspring/decimal"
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

func (a *DollarAmount) FromDeciaml(d decimal.Decimal) *DollarAmount {

	d = d.Abs()

	a.Dollars = int(d.IntPart())

	decPart := d.Sub(d.Truncate(0)).Mul(decimal.New(100, 0))

	a.Cents = int(decPart.IntPart())

	return a
}

func (a *DollarAmount) ToDecimal() decimal.Decimal {
	dollars := decimal.New(int64(a.Dollars), 0)
	cents := decimal.New(int64(a.Cents), -2)

	return dollars.Add(cents)
}

func (a *DollarAmount) Compare(other DollarAmount) int {
	return a.ToDecimal().Cmp(other.ToDecimal())
}

func (a *DollarAmount) IsLteZero() bool {
	return a.ToDecimal().LessThanOrEqual(decimal.Zero)
}
