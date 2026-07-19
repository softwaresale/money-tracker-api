
-- name: ExpenseWindowdSummaryTotalSpending :one
SELECT SUM(amount_dollars) AS total_dollars, SUM(amount_cents) AS total_cents
FROM expense_window_user_expenses
WHERE
    expense_window_pkid = @expense_window_pkid;

-- name: ExpenseWindowSummaryGetTotalSpendingByUser :many
SELECT sqlc.embed(app_user), SUM(amount_dollars) AS total_dollars, SUM(amount_cents) AS total_cents
FROM expense_window_user_expenses
INNER JOIN app_user ON app_user.pkid = expense_window_user_expenses.user_id
WHERE
    expense_window_user_expenses.expense_window_pkid = @expense_window_pkid
GROUP BY app_user.pkid
ORDER BY app_user.family_name, app_user.given_name;

-- name: ExpenseWindowSummaryGetUserSpendingByCategory :many
SELECT
    sqlc.embed(app_user),
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.household_id AS expense_category_household_id,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color,
    SUM(amount_dollars) AS total_dollars,
    SUM(amount_cents) AS total_cents
FROM expense_window_user_expenses
INNER JOIN app_user         ON app_user.pkid = expense_window_user_expenses.user_id
LEFT  JOIN expense_category ON expense_category.pkid = expense_window_user_expenses.category_id
WHERE
    expense_window_user_expenses.expense_window_pkid = @expense_window_pkid
GROUP BY app_user.pkid, expense_category.pkid
ORDER BY app_user.family_name, app_user.given_name;

-- name: ExpenseWindowSummaryGetTotalSpendingByCategory :many
SELECT
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.household_id AS expense_category_household_id,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color,
    SUM(amount_dollars) AS total_dollars,
    SUM(amount_cents) AS total_cents
FROM expense_window_user_expenses
LEFT  JOIN expense_category ON expense_category.pkid = expense_window_user_expenses.category_id
WHERE
    expense_window_user_expenses.expense_window_pkid = @expense_window_pkid
GROUP BY expense_category.pkid
ORDER BY expense_category.pkid;
