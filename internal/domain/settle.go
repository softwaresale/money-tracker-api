package domain

import "github.com/shopspring/decimal"

type WindowSettleUserCategoryContribution struct {
	User               AppUser
	Category           ExpenseCategoryMetadata
	CategoryTotal      DollarAmount
	UserTotal          DollarAmount
	UserPercent        float32
	UserResponsibility DollarAmount // negative sign suggest that user under-paid their responsibilty. Positive suggest they overpaid
	UserContribution   UserContribution
}

type UserContributionType uint8

const (
	UserContributionTypeOverpayed UserContributionType = iota
	UserContributionTypeUnderpayed
)

func (c UserContributionType) String() string {
	if c == UserContributionTypeUnderpayed {
		return "under"
	}

	return "over"
}

type UserContribution struct {
	Type           UserContributionType
	CurrencyAmount decimal.Decimal
}

func (u *UserContribution) FromDecimal(dec decimal.Decimal) {
	u.Type = UserContributionTypeOverpayed
	if dec.Sign() < 0 {
		u.Type = UserContributionTypeUnderpayed
	}

	u.CurrencyAmount = dec.Abs()
}

func (u *UserContribution) GetDollarAmount() DollarAmount {
	var amt DollarAmount
	amt.FromDeciaml(u.CurrencyAmount)
	return amt
}

type Payment struct {
	Payer  AppUser
	Payee  AppUser
	Amount DollarAmount
}

type WindowSettle struct {
	WindowMetadata ExpenseWindowMetadata
	Payments       []Payment
	Breakdown      []WindowSettleUserCategoryContribution
}
