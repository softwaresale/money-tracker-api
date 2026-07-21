package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maruel/ksid"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
	"github.com/softwaresale/money-tracker-api/internal/apperr"
	"github.com/softwaresale/money-tracker-api/internal/db"
	"github.com/softwaresale/money-tracker-api/internal/db/dbgen"
	"github.com/softwaresale/money-tracker-api/internal/domain"
	"github.com/softwaresale/money-tracker-api/internal/ops"
)

func WindowSettleGetData(ctx context.Context, conn *pgxpool.Pool, windowGUID ksid.ID) (*domain.WindowSettle, error) {

	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	window, err := db.ExpenseWindowGetByGUID(ctx, queries, windowGUID)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to get expense window by guid")
		return nil, apperr.Of(err).WithMsg("failed to get window metadata")
	}

	contributionRows, err := db.ExpenseWindowSettleGetUserCategoryResponsibilities(ctx, queries, window.HouseholdPK, window.PK)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to get user expense category rows")
		return nil, apperr.Of(err).WithMsg("failed to get user expense category data")
	}

	if err = txn.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx
	}

	// actually make something out of this...
	settle := buildWindowSettleData(*window, contributionRows)

	return &settle, nil
}

func WindowSettleCloseWindowAndBeginNew(ctx context.Context, conn *pgxpool.Pool, windowGUID ksid.ID) (*domain.ExpenseWindowMetadata, error) {
	txn, err := conn.Begin(ctx)
	if err != nil {
		log.Err(err).Msg("failed to begin transaction")
		return nil, apperr.CodeBeginTx
	}
	defer db.SafeRollback(ctx, txn)

	queries := dbgen.New(txn)

	// get the window so that we have the household PK
	existingHousehold, err := db.ExpenseWindowGetByGUID(ctx, queries, windowGUID)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to get window metadata")
		return nil, apperr.Of(err).WithMsg("failed to get window by GUID")
	}

	// first, set the payment date on the selected window to today's date
	today := time.Now()
	err = db.ExpenseWindowUpdate(ctx, queries, windowGUID, domain.ExpenseWindowMetadata{
		PaidDate: &today,
	})
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to update paid on date for window")
		return nil, apperr.Of(err).WithMsg("failed to update window paid on date")
	}

	// now that that window is closed, create a new one for this household
	newWindow, err := ops.ExpenseWindowCreateForHouseholdPK(ctx, queries, existingHousehold.HouseholdPK)
	if err != nil {
		log.Err(err).Stringer("windowGUID", windowGUID).Msg("failed to create new window for household")
		return nil, err
	}

	if err = txn.Commit(ctx); err != nil {
		log.Err(err).Msg("failed to commit transaction")
		return nil, apperr.CodeCommitTx
	}

	return newWindow, nil
}

func buildWindowSettleData(metadata domain.ExpenseWindowMetadata, rows []domain.WindowSettleUserCategoryContribution) domain.WindowSettle {

	categories := make(map[ksid.ID][]*domain.WindowSettleUserCategoryContribution)

	for idx := range rows {
		row := &rows[idx]
		categories[row.Category.Guid] = append(categories[row.Category.Guid], row)
	}

	// within each category group, figure out a set of payments
	allPayments := make([]domain.Payment, 0)
	for _, categoryRows := range categories {
		payments := collectCategoryPayments(categoryRows)
		allPayments = append(allPayments, payments...)
	}

	// now that we have all payments, we can now sum them all together
	simplifiedPayments := reducePayments(allPayments)

	return domain.WindowSettle{
		WindowMetadata: metadata,
		Payments:       simplifiedPayments,
		Breakdown:      rows,
	}
}

type simplifiedContrib struct {
	userID  domain.UID
	contrib domain.UserContribution
}

func (s simplifiedContrib) ContribAmount() decimal.Decimal {
	return s.contrib.CurrencyAmount
}

func (s simplifiedContrib) String() string {
	return fmt.Sprintf("%s %s", s.userID, s.contrib)
}

func collectCategoryPayments(categoryValues []*domain.WindowSettleUserCategoryContribution) []domain.Payment {

	users := make(map[domain.UID]*domain.AppUser)
	for _, row := range categoryValues {
		users[row.User.UID] = &row.User
	}

	contribs := make([]simplifiedContrib, len(categoryValues))
	for idx := range categoryValues {
		contribs[idx].userID = categoryValues[idx].User.UID
		contribs[idx].contrib = categoryValues[idx].UserContribution
	}

	// now that we have underpayers and overpayers, allocate payments until we run out
	overpayers := slices.Clone(contribs)
	overpayers = slices.DeleteFunc(overpayers, func(item simplifiedContrib) bool {
		return item.contrib.Type != domain.UserContributionTypeOverpayed
	})
	slices.SortStableFunc(overpayers, func(left, right simplifiedContrib) int {
		return left.ContribAmount().Compare(right.ContribAmount())
	})

	underpayers := slices.DeleteFunc(contribs, func(row simplifiedContrib) bool {
		return row.contrib.Type != domain.UserContributionTypeUnderpayed
	})
	slices.SortStableFunc(underpayers, func(left, right simplifiedContrib) int {
		return left.ContribAmount().Compare(right.ContribAmount())
	})

	payments := make([]domain.Payment, 0)

	// now that we have overpayers and underpayers, start allocating payments from the underpayers to the overpayers
	for underIdx := range underpayers {

		for overIdx := range overpayers {

			// if underpayer is less than or equal to zero, then he is settled
			if underpayers[underIdx].ContribAmount().LessThanOrEqual(decimal.Zero) {
				break
			}

			// if this overpayer is zero, then it has been taken care of
			if overpayers[overIdx].ContribAmount().LessThanOrEqual(decimal.Zero) {
				continue
			}

			var paymentAmount decimal.Decimal

			if underpayers[underIdx].ContribAmount().GreaterThanOrEqual(overpayers[overIdx].ContribAmount()) {
				// if underpayer can cover all of overpayer, then allocate it
				paymentAmount = overpayers[overIdx].ContribAmount()
				underpayers[underIdx].contrib.CurrencyAmount = underpayers[underIdx].ContribAmount().Sub(overpayers[overIdx].ContribAmount())
				overpayers[overIdx].contrib.CurrencyAmount = decimal.Zero
			} else {
				// if underpayers cannot cover all of the overpayer, then allocate as much as it can and move on
				paymentAmount = underpayers[underIdx].ContribAmount()
				overpayers[overIdx].contrib.CurrencyAmount = overpayers[overIdx].ContribAmount().Sub(underpayers[underIdx].ContribAmount())
				underpayers[underIdx].contrib.CurrencyAmount = decimal.Zero
			}

			var dollarAmount domain.DollarAmount
			dollarAmount.FromDeciaml(paymentAmount)

			payments = append(payments, domain.Payment{
				Payer:  *(users[underpayers[underIdx].userID]),
				Payee:  *(users[overpayers[overIdx].userID]),
				Amount: dollarAmount,
			})
		}
	}

	return payments
}

type paymentPair struct {
	payer domain.UID
	payee domain.UID
}

func newPaymentPair(left, right domain.UID) paymentPair {
	if string(left) > string(right) {
		return paymentPair{
			payer: right,
			payee: left,
		}
	}

	return paymentPair{
		payer: left,
		payee: right,
	}
}

func reducePayments(payments []domain.Payment) []domain.Payment {

	users := make(map[domain.UID]*domain.AppUser)
	for _, row := range payments {
		users[row.Payer.UID] = &row.Payer
		users[row.Payee.UID] = &row.Payee
	}

	paymentGraph := make(map[domain.UID]map[domain.UID]decimal.Decimal)
	pairs := make(map[paymentPair]bool)

	for _, payment := range payments {
		paymentGraph[payment.Payer.UID] = make(map[domain.UID]decimal.Decimal)

		pair := newPaymentPair(payment.Payer.UID, payment.Payee.UID)
		pairs[pair] = true
	}

	for _, payment := range payments {
		originalAmount := paymentGraph[payment.Payer.UID][payment.Payee.UID]
		paymentGraph[payment.Payer.UID][payment.Payee.UID] = originalAmount.Add(payment.Amount.ToDecimal())
	}

	simplifiedPayments := make([]domain.Payment, 0, len(payments))

	// now that we have our payment graph, we can find the simplified result of payments
	for pair := range pairs {

		payerToPayee := paymentGraph[pair.payer][pair.payee]
		payeeToPayer := paymentGraph[pair.payee][pair.payer]

		simplifiedAmount := payerToPayee.Sub(payeeToPayer)

		payer := pair.payer
		payee := pair.payee

		// if cancelled out, skip
		if simplifiedAmount.IsZero() {
			continue
		} else if simplifiedAmount.LessThan(decimal.Zero) {
			// if less than zero, then payee owes payer more, and so the roles flip
			payer = pair.payee
			payee = pair.payer

			simplifiedAmount = simplifiedAmount.Neg()
		}

		var dollarAmount domain.DollarAmount
		dollarAmount.FromDeciaml(simplifiedAmount)

		simplifiedPayments = append(simplifiedPayments, domain.Payment{
			Payer:  *users[payer],
			Payee:  *users[payee],
			Amount: dollarAmount,
		})
	}

	return simplifiedPayments
}
