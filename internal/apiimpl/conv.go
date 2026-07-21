package apiimpl

import (
	"time"

	"github.com/softwaresale/money-tracker-api/api"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func householdMetadataToApi(a *api.HouseholdMetadata, d *domain.HouseholdMetadata) *api.HouseholdMetadata {
	if a == nil {
		a = new(api.HouseholdMetadata)
	}

	a.Guid = d.Guid.String()
	a.Name = d.Name

	return a
}

func householdToHouseholdApi(a *api.Household, d *domain.Household) *api.Household {
	if a == nil {
		a = new(api.Household)
	}

	a.Guid = d.Guid.String()
	a.Name = d.Name

	expenseWindowDomainToApi(&a.CurrentWindow, &d.CurrentWindow)

	a.RecentWindows = make([]api.ExpenseWindowMetadata, len(d.RecentWindows))
	for idx := range d.RecentWindows {
		expenseWindowMetadataToApi(&a.RecentWindows[idx], &d.RecentWindows[idx])
	}

	return a
}

func expenseWindowDomainToApi(a *api.ExpenseWindow, d *domain.ExpenseWindow) *api.ExpenseWindow {
	if a == nil {
		a = new(api.ExpenseWindow)
	}

	a.Guid = d.Guid.String()
	a.StartDate = dateToString(d.StartDate)
	a.PaidDate = nil
	if d.PaidDate != nil {
		dateStr := dateToString(*d.PaidDate)
		a.PaidDate = &dateStr
	}

	a.VariableExpenses = make([]api.VariableExpense, len(d.VariableExpenses))
	for idx := range d.VariableExpenses {
		variableExpenseDomainToApi(&a.VariableExpenses[idx], &d.VariableExpenses[idx])
	}

	a.FixedExpenses = make([]api.FixedExpenseInstance, len(d.FixedExpenses))
	for idx := range d.FixedExpenses {
		fixedExpenseInstanceDomainToApi(&a.FixedExpenses[idx], &d.FixedExpenses[idx])
	}

	return a
}

func expenseWindowMetadataToApi(a *api.ExpenseWindowMetadata, d *domain.ExpenseWindowMetadata) *api.ExpenseWindowMetadata {
	if a == nil {
		a = new(api.ExpenseWindowMetadata)
	}

	a.Guid = d.Guid.String()
	a.StartDate = dateToString(d.StartDate)
	if d.PaidDate != nil {
		dateStr := dateToString(*d.PaidDate)
		a.PaidDate = &dateStr
	}

	return a
}

func variableExpenseDomainToApi(a *api.VariableExpense, d *domain.VariableExpense) *api.VariableExpense {
	if a == nil {
		a = new(api.VariableExpense)
	}

	a.Guid = d.Guid.String()
	a.Description = d.Description
	dollarAmountDomainToApi(&a.Amount, &d.Amount)
	a.PaidOn = dateToString(d.PaidOn)
	if d.Category.PK > 0 {
		a.Category = expenseCategoryMetadataDomainToApi(a.Category, &d.Category)
	}
	appUserDomainToApi(&a.PaidBy, &d.CreatedBy)

	return a
}

func dateToString(d time.Time) string {
	return d.Format(time.RFC1123Z)
}

func fixedExpenseMetadataDomainToApi(a *api.FixedExpenseMetadata, d *domain.FixedExpenseMetadata) *api.FixedExpenseMetadata {
	if a == nil {
		a = new(api.FixedExpenseMetadata)
	}

	a.Guid = d.Guid.String()
	a.Description = d.Description
	dollarAmountDomainToApi(&a.Amount, &d.Amount)

	return a
}

func fixedExpenseDomainToApi(a *api.FixedExpense, d *domain.FixedExpense) *api.FixedExpense {
	if a == nil {
		a = new(api.FixedExpense)
	}

	a.Guid = d.Guid.String()
	a.Description = d.Description
	expenseCategoryMetadataDomainToApi(&a.Category, &d.Category)
	appUserDomainToApi(&a.DefaultPaidBy, &d.DefaultPaidBy)
	dollarAmountDomainToApi(&a.Amount, &d.Amount)

	return a
}

func fixedExpenseInstanceDomainToApi(a *api.FixedExpenseInstance, d *domain.FixedExpenseInstance) *api.FixedExpenseInstance {
	if a == nil {
		a = new(api.FixedExpenseInstance)
	}

	a.Guid = d.Guid.String()
	a.Description = d.Description
	expenseCategoryMetadataDomainToApi(&a.Category, &d.Category)
	appUserDomainToApi(&a.PaidBy, &d.PaidBy)
	dollarAmountDomainToApi(&a.Amount, &d.Amount)

	return a
}

func appUserDomainToApi(a *api.AppUser, d *domain.AppUser) *api.AppUser {
	if a == nil {
		a = new(api.AppUser)
	}

	a.Uid = string(d.UID)
	a.FamilyName = d.FamilyName
	a.GivenName = d.GivenName

	return a
}

func dollarAmountDomainToApi(a *api.DollarAmount, d *domain.DollarAmount) *api.DollarAmount {
	if a == nil {
		a = new(api.DollarAmount)
	}

	a.Dollars = d.Dollars
	a.Cents = d.Cents

	return a
}

func userContributionDomainToApi(a *api.UserContribution, d *domain.UserContribution) *api.UserContribution {
	if a == nil {
		a = new(api.UserContribution)
	}

	dollarAmount := d.GetDollarAmount()
	dollarAmountDomainToApi(&a.Amount, &dollarAmount)

	a.ContribType = d.Type.String()

	return a
}

func expenseCategoryMetadataDomainToApi(a *api.ExpenseCategoryMetadata, d *domain.ExpenseCategoryMetadata) *api.ExpenseCategoryMetadata {
	if a == nil {
		a = new(api.ExpenseCategoryMetadata)
	}

	a.Guid = d.Guid.String()
	a.Name = d.Name
	a.Description = d.Description
	a.Color = d.Color

	return a
}

func expenseCategoryDomainToApi(a *api.ExpenseCategory, d *domain.ExpenseCategory) *api.ExpenseCategory {
	if a == nil {
		a = new(api.ExpenseCategory)
	}

	a.Guid = d.Guid.String()
	a.Name = d.Name
	a.Description = d.Description
	a.Color = d.Color

	a.Percentages = make([]api.ExpenseCategoryPercentage, len(d.Percentages))
	for idx := range d.Percentages {
		expenseCategoryPercentageDomainToApi(&a.Percentages[idx], &d.Percentages[idx])
	}

	return a
}

func expenseCategoryPercentageDomainToApi(a *api.ExpenseCategoryPercentage, d *domain.ExpenseCategoryPercentage) *api.ExpenseCategoryPercentage {
	if a == nil {
		a = new(api.ExpenseCategoryPercentage)
	}

	appUserDomainToApi(&a.User, &d.User)
	a.Percentage = d.Percentage

	return a
}

func windowSummaryDomainToApi(a *api.WindowSummary, d *domain.ExpenseWindowSummary) *api.WindowSummary {
	if a == nil {
		a = new(api.WindowSummary)
	}

	dollarAmountDomainToApi(&a.Total, &d.Total)

	a.ByCategory = make([]api.WindowSummaryCategoryTotal, len(d.ByCategory))
	for idx := range d.ByCategory {
		categoryTotalDomainToApi(&a.ByCategory[idx], &d.ByCategory[idx])
	}

	a.ByUser = make([]api.WindowSummaryUserSpending, len(d.ByUser))
	for idx := range d.ByUser {
		appUserDomainToApi(&a.ByUser[idx].User, &d.ByUser[idx].User)
		dollarAmountDomainToApi(&a.ByUser[idx].Total, &d.ByUser[idx].Total)
	}

	a.UserCategory = make([]api.WindowSummaryUserCategoryTotals, len(d.UserCategory))
	for idx := range d.UserCategory {
		appUserDomainToApi(&a.UserCategory[idx].User, &d.UserCategory[idx].User)
		a.UserCategory[idx].Categories = make([]api.WindowSummaryCategoryTotal, len(d.UserCategory[idx].Categories))
		for catIdx := range d.UserCategory[idx].Categories {
			categoryTotalDomainToApi(&a.UserCategory[idx].Categories[catIdx], &d.UserCategory[idx].Categories[catIdx])
		}
	}

	return a
}

func categoryTotalDomainToApi(a *api.WindowSummaryCategoryTotal, d *domain.CategoryTotal) *api.WindowSummaryCategoryTotal {
	if a == nil {
		a = new(api.WindowSummaryCategoryTotal)
	}

	expenseCategoryMetadataDomainToApi(&a.Category, &d.Category)
	dollarAmountDomainToApi(&a.Total, &d.Total)

	return a
}

func paymentDomainToApi(a *api.WindowSettlePayment, d *domain.Payment) *api.WindowSettlePayment {

	if a == nil {
		a = new(api.WindowSettlePayment)
	}

	appUserDomainToApi(&a.Payer, &d.Payer)
	appUserDomainToApi(&a.Payee, &d.Payee)
	dollarAmountDomainToApi(&a.Amount, &d.Amount)

	return a
}

func settlementUserContributionDomainToApi(a *api.WindowSettleUserCategoryContribution, d *domain.WindowSettleUserCategoryContribution) *api.WindowSettleUserCategoryContribution {

	if a == nil {
		a = new(api.WindowSettleUserCategoryContribution)
	}

	appUserDomainToApi(&a.User, &d.User)
	expenseCategoryMetadataDomainToApi(&a.Category, &d.Category)

	dollarAmountDomainToApi(&a.CategoryTotal, &d.CategoryTotal)
	dollarAmountDomainToApi(&a.UserTotal, &d.UserTotal)
	dollarAmountDomainToApi(&a.UserResponsibility, &d.UserResponsibility)
	a.UserPercent = d.UserPercent
	userContributionDomainToApi(&a.UserContribution, &d.UserContribution)

	return a
}

func windowSettleDomainToApi(a *api.WindowSettle, d *domain.WindowSettle) *api.WindowSettle {
	if a == nil {
		a = new(api.WindowSettle)
	}

	expenseWindowMetadataToApi(&a.Window, &d.WindowMetadata)

	a.Payments = make([]api.WindowSettlePayment, len(d.Payments))
	for idx := range d.Payments {
		paymentDomainToApi(&a.Payments[idx], &d.Payments[idx])
	}

	a.Breakdown = make([]api.WindowSettleUserCategoryContribution, len(d.Breakdown))
	for idx := range d.Breakdown {
		settlementUserContributionDomainToApi(&a.Breakdown[idx], &d.Breakdown[idx])
	}

	return a
}
