
-- name: WindowSettleUserCategoryResponsibilities :many
WITH
    user_category_totals AS (
        SELECT
            household_members.household_id,
            household_members.user_id,
            expense_category.pkid AS category_id,
            coalesce(
                SUM(amount_dollars)::numeric(6, 2) + (SUM(amount_cents)::numeric(6, 2) / 100),
                0
            )::money AS total_amount
        FROM
            household_members
            INNER JOIN expense_category ON expense_category.household_id = household_members.household_id
            LEFT JOIN expense_window_user_expenses ON expense_window_user_expenses.category_id = expense_category.pkid
            AND expense_window_user_expenses.user_id = household_members.user_id
            AND expense_window_user_expenses.expense_window_pkid = @window_pkid
        WHERE
            household_members.household_id = @household_pkid
        GROUP BY
            household_members.household_id,
            household_members.user_id,
            expense_category.pkid
    ),
    category_totals AS (
        SELECT
            user_category_totals.category_id,
            SUM(total_amount) AS total_amount
        FROM
            user_category_totals
        GROUP BY
            user_category_totals.category_id
    ),
    user_category_percentages AS (
        SELECT
            user_category_totals.user_id,
            user_category_totals.category_id,
            coalesce(
                expense_category_percentage.percentage,
                household_default_percentage.percentage
            ) AS user_percentage
        FROM
            user_category_totals
            INNER JOIN household_default_percentage ON household_default_percentage.user_id = user_category_totals.user_id
            AND household_default_percentage.household_id = user_category_totals.household_id
            LEFT JOIN expense_category_percentage ON expense_category_percentage.user_id = user_category_totals.user_id
            AND expense_category_percentage.category_id = user_category_totals.category_id
    )
SELECT
    sqlc.embed(app_user),
    sqlc.embed(expense_category),
    category_totals.total_amount::NUMERIC(6, 2) AS category_total,
    user_category_totals.total_amount::NUMERIC(6, 2) AS user_total,
    user_category_percentages.user_percentage::NUMERIC(6, 2) AS user_percent,
    (
        category_totals.total_amount * user_category_percentages.user_percentage
    )::NUMERIC(6, 2) AS user_responsibility,
    (
        user_category_totals.total_amount - (
            category_totals.total_amount * user_category_percentages.user_percentage
        )
    )::NUMERIC(6, 2) AS user_contribution
FROM
    user_category_totals
    INNER JOIN category_totals ON category_totals.category_id = user_category_totals.category_id
    INNER JOIN user_category_percentages ON user_category_percentages.user_id = user_category_totals.user_id AND user_category_percentages.category_id = user_category_totals.category_id
    INNER JOIN app_user ON app_user.pkid = user_category_totals.user_id
    INNER JOIN expense_category ON expense_category.pkid = user_category_totals.category_id
ORDER BY
    user_category_totals.user_id,
    user_category_totals.category_id;
