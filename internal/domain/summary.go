package domain

type UserSpending struct {
	User  AppUser
	Total DollarAmount
}

type CategoryTotal struct {
	Category ExpenseCategoryMetadata
	Total    DollarAmount
}

type UserCategoryTotals struct {
	User       AppUser
	Categories []CategoryTotal
}

type ExpenseWindowSummary struct {
	Total        DollarAmount
	ByUser       []UserSpending
	ByCategory   []CategoryTotal
	UserCategory []UserCategoryTotals
}
