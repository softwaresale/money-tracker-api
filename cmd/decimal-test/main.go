package main

import (
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func main() {
	dollar := domain.DollarAmount{
		Dollars: 65,
		Cents:   43,
	}

	dollarDec := dollar.ToDecimal()

	isLteZero := dollarDec.LessThanOrEqual(decimal.Zero)

	fmt.Printf("%s <= %s == %v\n", dollarDec, decimal.Zero, isLteZero)
}
