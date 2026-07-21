
-- name: WindowSettleUserCategoryResponsibilities :many
WITH
user_category_totals AS (
    SELECT
        expense_category.household_id,
        expense_category.pkid AS category_id,
        household_members.user_id AS user_id,
        COALESCE(SUM(expense_window_user_expenses.amount_dollars), 0) AS total_dollars,
        COALESCE(SUM(expense_window_user_expenses.amount_cents), 0) AS total_cents
    FROM expense_category
    INNER JOIN household_members ON household_members.household_id = expense_category.household_id
    LEFT  JOIN expense_window_user_expenses ON expense_window_user_expenses.category_id = expense_category.pkid AND household_members.user_id = expense_window_user_expenses.user_id
    WHERE
        expense_category.household_id = @household_pkid AND
        expense_window_user_expenses.expense_window_pkid = @expense_window_pkid OR expense_window_user_expenses.expense_window_pkid IS NULL
    GROUP BY expense_category.pkid, household_members.user_id
    ORDER BY expense_category.pkid
),
category_totals AS (
    SELECT
        expense_category.household_id,
        expense_category.pkid AS category_id,
        COALESCE(SUM(expense_window_user_expenses.amount_dollars), 0) AS total_dollars,
        COALESCE(SUM(expense_window_user_expenses.amount_cents), 0) AS total_cents
    FROM expense_category
    LEFT  JOIN expense_window_user_expenses ON expense_window_user_expenses.category_id = expense_category.pkid
    WHERE
        expense_category.household_id = @household_pkid AND
        expense_window_user_expenses.expense_window_pkid = @expense_window_pkid OR expense_window_user_expenses.expense_window_pkid IS NULL
    GROUP BY expense_category.pkid
    ORDER BY expense_category.pkid
),
user_category_breakdown AS (
    SELECT
        user_category_totals.category_id,
        (
            (category_totals.total_dollars + (category_totals.total_cents / 100))::NUMERIC(6, 2) +
            ((category_totals.total_cents % 100)::NUMERIC(6, 2) / 100)
        )::MONEY as category_total,
        user_category_totals.user_id,
        (
            (user_category_totals.total_dollars + (user_category_totals.total_cents / 100))::NUMERIC(6,2) +
            ((user_category_totals.total_cents % 100)::NUMERIC(6,2) / 100)
        )::MONEY as user_total,
        COALESCE(expense_category_percentage.percentage, household_default_percentage.percentage) AS user_percent
    FROM user_category_totals
    INNER JOIN category_totals ON category_totals.category_id = user_category_totals.category_id
    LEFT  JOIN expense_category_percentage ON expense_category_percentage.category_id = user_category_totals.category_id AND expense_category_percentage.user_id = user_category_totals.user_id
    INNER JOIN household_default_percentage ON household_default_percentage.household_id = user_category_totals.household_id AND household_default_percentage.user_id = user_category_totals.user_id
    ORDER BY category_totals.category_id
)
SELECT
    sqlc.embed(expense_category),
    user_category_breakdown.category_total::NUMERIC(12, 2) AS category_total,
    sqlc.embed(app_user),
    user_category_breakdown.user_total::NUMERIC(12, 2) AS user_total,
    user_category_breakdown.user_percent,
    (user_category_breakdown.user_percent * user_category_breakdown.category_total)::NUMERIC(12, 2) AS user_responsibility,
    (
        (user_category_breakdown.user_total) - (user_category_breakdown.user_percent * user_category_breakdown.category_total)
    )::NUMERIC(12, 2) AS user_contribution
FROM user_category_breakdown
INNER JOIN expense_category ON expense_category.pkid = user_category_breakdown.category_id
INNER JOIN app_user         ON app_user.pkid = user_category_breakdown.user_id
ORDER BY user_category_breakdown.category_id, user_category_breakdown.user_id;

