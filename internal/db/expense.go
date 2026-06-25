package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/maruel/ksid"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
)

func VariableExpenseGetAllByWindowPKIDWithCategoryAndUser(ctx context.Context, querier dbgen.Querier, windowPKID int64) ([]domain.VariableExpense, error) {

	rows, err := querier.ExpenseGetAllByWindowPKIDWithCategoryAndUser(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	expenses := make([]domain.VariableExpense, len(rows))
	for idx := range rows {

		expense := &expenses[idx]
		row := &rows[idx]
		expense.PK = row.ExpensePkid
		expense.Guid = dbGuidToKsidGuid(int64(row.ExpenseGuid))
		expense.PaidOn = dbTimeToTime(row.ExpensePaidOn)
		expense.Description = row.ExpenseDescription
		expense.Amount.Dollars = int(row.ExpenseAmountDollars)
		expense.Amount.Cents = int(row.ExpenseAmountCents)
		expense.CreatedBy = domain.AppUser{
			PK:         row.AppUserPkid,
			UID:        domain.UID(row.AppUserUid),
			FamilyName: row.AppUserFamilyName,
			GivenName:  row.AppUserGivenName,
		}
		if row.ExpenseCategoryPkid.Valid {
			expense.Category = domain.ExpenseCategoryMetadata{
				PK:          row.ExpenseCategoryPkid.Int64,
				Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
				Name:        row.ExpenseCategoryName.String,
				Description: row.ExpenseCategoryDescription.String,
				Color:       row.ExpenseCategoryColor.String,
			}
		}
	}

	return expenses, nil
}

func FixedExpenseGetAllMetadataByHouseholdGUIDWithCategoryAndUser(ctx context.Context, querier dbgen.Querier, householdGUID ksid.ID) ([]domain.FixedExpense, error) {
	rows, err := querier.FixedExpenseGetAllByHouseholdGUIDWithCategoryAndDefaultUser(ctx, ksidGuidToDbGuid(householdGUID))
	if err != nil {
		return nil, err
	}

	expenses := make([]domain.FixedExpense, len(rows))
	for idx := range rows {
		row := &rows[idx]
		expense := &expenses[idx]

		expense.PK = row.FixedExpensePkid
		expense.Guid = dbGuidToKsidGuid(int64(row.FixedExpenseGuid))
		expense.Description = row.FixedExpenseDescription
		expense.Amount.Dollars = int(row.FixedExpenseAmountDollars)
		expense.Amount.Cents = int(row.FixedExpenseAmountCents)
		expense.DefaultPaidBy = domain.AppUser{
			PK:         row.AppUserPkid,
			UID:        domain.UID(row.AppUserUid),
			FamilyName: row.AppUserFamilyName,
			GivenName:  row.AppUserGivenName,
		}
		if row.ExpenseCategoryPkid.Valid {
			expense.Category = domain.ExpenseCategoryMetadata{
				PK:          row.ExpenseCategoryPkid.Int64,
				Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
				Name:        row.ExpenseCategoryName.String,
				Description: row.ExpenseCategoryDescription.String,
				Color:       row.ExpenseCategoryColor.String,
			}
		}
	}

	return expenses, nil
}

func FixedExpensesGetAllInstancesByWindowWithCategoryAndUser(ctx context.Context, querier dbgen.Querier, windowPKID int64) ([]domain.FixedExpenseInstance, error) {
	rows, err := querier.FixedExpenseGetAllInstancesByWindowIdWithCategoryAndUser(ctx, windowPKID)
	if err != nil {
		return nil, err
	}

	expenses := make([]domain.FixedExpenseInstance, len(rows))
	for idx := range rows {

		expense := &expenses[idx]
		row := &rows[idx]
		expense.PK = row.FixedExpensePkid
		expense.Guid = dbGuidToKsidGuid(int64(row.FixedExpenseGuid))
		expense.Description = row.FixedExpenseDescription
		expense.Amount.Dollars = int(row.FixedExpenseAmountDollars)
		expense.Amount.Cents = int(row.FixedExpenseAmountCents)
		expense.PaidBy = domain.AppUser{
			PK:         row.AppUserPkid,
			UID:        domain.UID(row.AppUserUid),
			FamilyName: row.AppUserFamilyName,
			GivenName:  row.AppUserGivenName,
		}
		if row.ExpenseCategoryPkid.Valid {
			expense.Category = domain.ExpenseCategoryMetadata{
				PK:          row.ExpenseCategoryPkid.Int64,
				Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
				Name:        row.ExpenseCategoryName.String,
				Description: row.ExpenseCategoryDescription.String,
				Color:       row.ExpenseCategoryColor.String,
			}
		}
	}

	return expenses, nil
}

func VariableExpenseCreateWithWindowGUID(ctx context.Context, querier dbgen.Querier, windowGUID ksid.ID, dto domain.VariableExpenseCreateDTO) (*domain.VariableExpenseMetadata, error) {

	expenseGUID := ksid.NewID()

	categoryGuid := pgtype.Int8{
		Int64: 0,
		Valid: false,
	}
	if dto.CategoryGUID != nil {
		categoryGuid.Int64 = int64(*dto.CategoryGUID)
		categoryGuid.Valid = true
	}

	pkid, err := querier.ExpenseCreateWithWindowGUID(ctx, dbgen.ExpenseCreateWithWindowGUIDParams{
		ExpenseGuid:   ksidGuidToDbGuid(expenseGUID),
		PaidOn:        timeToDbTime(dto.PaidOn),
		WindowGuid:    ksidGuidToDbGuid(windowGUID),
		CategoryGuid:  categoryGuid,
		CreatedByUid:  string(dto.PaidByUID),
		Description:   dto.Description,
		AmountDollars: int32(dto.Amount.Dollars),
		AmountCents:   int32(dto.Amount.Cents),
	})
	if err != nil {
		return nil, err
	}

	return &domain.VariableExpenseMetadata{
		PK:          pkid,
		Guid:        expenseGUID,
		PaidOn:      dto.PaidOn,
		Description: dto.Description,
		Amount:      dto.Amount,
	}, nil
}

func FixedExpenseCreateWithHouseholdGUID(ctx context.Context, querier dbgen.Querier, householdGUID ksid.ID, dto domain.FixedExpenseCreateDTO) (*domain.FixedExpenseMetadata, error) {

	expenseGUID := ksid.NewID()

	pkid, err := querier.FixedExpenseCreateWithHouseholdGUID(ctx, dbgen.FixedExpenseCreateWithHouseholdGUIDParams{
		Guid:             ksidGuidToDbGuid(expenseGUID),
		HouseholdGuid:    ksidGuidToDbGuid(householdGUID),
		CategoryGuid:     ksidGuidToDbGuid(dto.CategoryGUID),
		Description:      dto.Description,
		DefaultPaidByUid: string(dto.DefaultPaidByUID),
		AmountDollars:    int32(dto.Amount.Dollars),
		AmountCents:      int32(dto.Amount.Cents),
	})
	if err != nil {
		return nil, err
	}

	return &domain.FixedExpenseMetadata{
		PK:          pkid,
		Guid:        expenseGUID,
		Description: dto.Description,
		Amount:      dto.Amount,
	}, nil
}

func VariableExpenseGetByPKID(ctx context.Context, querier dbgen.Querier, pkid int64) (*domain.VariableExpense, error) {
	row, err := querier.ExpenseGetByPKIDWithCategoryAndUser(ctx, pkid)
	if err != nil {
		return nil, err
	}

	var expense domain.VariableExpense
	expense.PK = row.ExpensePkid
	expense.Guid = dbGuidToKsidGuid(int64(expense.Guid))
	expense.PaidOn = dbTimeToTime(row.ExpensePaidOn)
	expense.Description = row.ExpenseDescription
	expense.Amount.Dollars = int(row.ExpenseAmountDollars)
	expense.Amount.Cents = int(row.ExpenseAmountCents)
	expense.CreatedBy = domain.AppUser{
		PK:         row.AppUserPkid,
		UID:        domain.UID(row.AppUserUid),
		FamilyName: row.AppUserFamilyName,
		GivenName:  row.AppUserGivenName,
	}
	if row.ExpenseCategoryPkid.Valid {
		expense.Category = domain.ExpenseCategoryMetadata{
			PK:          row.ExpenseCategoryPkid.Int64,
			Guid:        dbGuidToKsidGuid(row.ExpenseCategoryGuid.Int64),
			Name:        row.ExpenseCategoryName.String,
			Description: row.ExpenseCategoryDescription.String,
			Color:       row.ExpenseCategoryColor.String,
		}
	}

	return &expense, nil
}

func FixedExpenseInstantiateForCurrentWindowByFixedExpensePKID(ctx context.Context, querier dbgen.Querier, fixedExpensePKID int64) error {
	return querier.FixedExpenseInstantiateForCurrentWindowByFixedExpensePK(ctx, fixedExpensePKID)
}

func variableExpenseEntityToDomain(d *domain.VariableExpenseMetadata, row *dbgen.Expense) *domain.VariableExpenseMetadata {
	if d == nil {
		d = new(domain.VariableExpenseMetadata)
	}

	d.PK = row.Pkid
	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.PaidOn = dbTimeToTime(row.PaidOn)
	d.Description = row.Description
	dbAmountToDollars(&d.Amount, row.AmountDollars, row.AmountCents)

	return d
}

func fixedExpenseEntityToDomain(d *domain.FixedExpenseMetadata, row *dbgen.FixedExpense) *domain.FixedExpenseMetadata {
	if d == nil {
		d = new(domain.FixedExpenseMetadata)
	}

	d.PK = row.Pkid
	d.Guid = dbGuidToKsidGuid(row.Guid)
	d.Description = row.Description
	dbAmountToDollars(&d.Amount, row.AmountDollars, row.AmountCents)

	return d
}

func dbAmountToDollars(d *domain.DollarAmount, dollars, cents int32) *domain.DollarAmount {
	if d == nil {
		d = new(domain.DollarAmount)
	}

	d.Dollars = int(dollars)
	d.Cents = int(cents)

	return d
}
