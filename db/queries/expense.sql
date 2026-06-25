
-- name: ExpenseCreateWithWindowPKID :exec
INSERT INTO expense (guid, paid_on, window_id, category_id, created_by, description, amount_dollars, amount_cents)
VALUES (
    @expense_guid,
    @paid_on,
    @window_pkid,
    (SELECT pkid FROM expense_category WHERE expense_category.guid = @category_guid),
    (SELECT pkid FROM app_user         WHERE app_user.uid = @created_by_uid),
    @description,
    @amount_dollars,
    @amount_cents  
);

-- name: ExpenseCreateWithWindowGUID :one
INSERT INTO expense (guid, paid_on, window_id, category_id, created_by, description, amount_dollars, amount_cents)
VALUES (
    @expense_guid,
    @paid_on,
    (SELECT pkid FROM expense_window   WHERE expense_window.guid = @window_guid),
    (SELECT pkid FROM expense_category WHERE expense_category.guid = sqlc.narg('category_guid')),
    (SELECT pkid FROM app_user         WHERE app_user.uid = @created_by_uid),
    @description,
    @amount_dollars,
    @amount_cents  
)
RETURNING pkid;

-- name: FixedExpenseCreateWithHouseholdGUID :one
INSERT INTO fixed_expense (guid, household_id, category_id, description, default_paid_by, amount_dollars, amount_cents)
VALUES (
    @guid,
    (SELECT pkid FROM household WHERE household.guid = @household_guid),
    (SELECT pkid FROM expense_category WHERE expense_category.guid = @category_guid),
    @description,
    (SELECT pkid FROM app_user WHERE app_user.uid = @default_paid_by_uid),
    @amount_dollars,
    @amount_cents
)
RETURNING pkid;

-- name: ExpenseDelete :exec
DELETE FROM expense
WHERE guid = @guid;

-- name: ExpenseGetAllByHousehold :many
SELECT expense.*
FROM expense
INNER JOIN household ON household.pkid = expense.household_id
WHERE
    household.guid = @household_guid;

-- name: ExpenseGetAllByHouseholdWithCategory :many
SELECT sqlc.embed(expense), sqlc.embed(expense_category)
FROM expense
INNER JOIN expense_category ON expense_category.pkid = expense.category_id
INNER JOIN household ON household.pkid = expense.household_id
WHERE
    household.guid = @household_guid;

-- name: ExpenseGetAllByWindowPKIDWithCategoryAndUser :many
SELECT
    expense.pkid AS expense_pkid,
    expense.guid AS expense_guid,
    expense.paid_on AS expense_paid_on,
    expense.description AS expense_description,
    expense.amount_dollars AS expense_amount_dollars,
    expense.amount_cents AS expense_amount_cents,
    app_user.pkid AS app_user_pkid,
    app_user.uid AS app_user_uid,
    app_user.family_name AS app_user_family_name,
    app_user.given_name AS app_user_given_name,
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color
FROM expense
INNER JOIN app_user ON app_user.pkid = expense.created_by
LEFT JOIN expense_category ON expense_category.pkid = expense.category_id
WHERE
    expense.window_id = @window_pkid
ORDER BY paid_on DESC;

-- name: FixedExpenseGetAllByHouseholdGUIDWithCategoryAndDefaultUser :many
SELECT
    fixed_expense.pkid AS fixed_expense_pkid,
    fixed_expense.guid AS fixed_expense_guid,
    fixed_expense.description AS fixed_expense_description,
    fixed_expense.amount_dollars AS fixed_expense_amount_dollars,
    fixed_expense.amount_cents AS fixed_expense_amount_cents,
    app_user.pkid AS app_user_pkid,
    app_user.uid AS app_user_uid,
    app_user.family_name AS app_user_family_name,
    app_user.given_name AS app_user_given_name,
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color
FROM fixed_expense
LEFT  JOIN expense_category ON fixed_expense.category_id = expense_category.pkid
INNER JOIN app_user         ON app_user.pkid = fixed_expense.default_paid_by
INNER JOIN household        ON household.pkid = fixed_expense.household_id
WHERE
    household.guid = @household_guid
ORDER BY expense_category.pkid DESC NULLS LAST; 

-- name: FixedExpenseGetAllInstancesByWindowIdWithCategoryAndUser :many
SELECT
    fixed_expense.pkid AS fixed_expense_pkid,
    fixed_expense.guid AS fixed_expense_guid,
    fixed_expense.description AS fixed_expense_description,
    fixed_expense.amount_dollars AS fixed_expense_amount_dollars,
    fixed_expense.amount_cents AS fixed_expense_amount_cents,
    app_user.pkid AS app_user_pkid,
    app_user.uid AS app_user_uid,
    app_user.family_name AS app_user_family_name,
    app_user.given_name AS app_user_given_name,
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color
FROM fixed_expense_instance
INNER JOIN fixed_expense    ON fixed_expense.pkid = fixed_expense_instance.fixed_expense_id
LEFT  JOIN expense_category ON fixed_expense.category_id = expense_category.pkid
INNER JOIN app_user         ON app_user.pkid = fixed_expense_instance.paid_by
WHERE
    fixed_expense_instance.window_id = @window_pkid
ORDER BY expense_category.pkid DESC NULLS LAST; 

-- name: ExpenseGetByPKIDWithCategoryAndUser :one
SELECT
    expense.pkid AS expense_pkid,
    expense.guid AS expense_guid,
    expense.paid_on AS expense_paid_on,
    expense.description AS expense_description,
    expense.amount_dollars AS expense_amount_dollars,
    expense.amount_cents AS expense_amount_cents,
    app_user.pkid AS app_user_pkid,
    app_user.uid AS app_user_uid,
    app_user.family_name AS app_user_family_name,
    app_user.given_name AS app_user_given_name,
    expense_category.pkid AS expense_category_pkid,
    expense_category.guid AS expense_category_guid,
    expense_category.name AS expense_category_name,
    expense_category.description AS expense_category_description,
    expense_category.color AS expense_category_color
FROM expense
INNER JOIN app_user         ON app_user.pkid = expense.created_by
LEFT  JOIN expense_category ON expense_category.pkid = expense.category_id
WHERE
    expense.pkid = @expense_pkid;

-- name: FixedExpenseInstantiateForWindowPKAndHouseholdPK :exec
INSERT INTO fixed_expense_instance (fixed_expense_id, window_id, paid_by)
SELECT fixed_expense.pkid, @window_pkid, fixed_expense.default_paid_by
FROM fixed_expense
WHERE
    fixed_expense.household_id = @household_pkid;

-- name: FixedExpenseInstantiateForCurrentWindowByFixedExpensePK :exec
INSERT INTO fixed_expense_instance (fixed_expense_id, window_id, paid_by)
SELECT fixed_expense.pkid, expense_window.pkid, fixed_expense.default_paid_by
FROM fixed_expense
INNER JOIN household      ON household.pkid = fixed_expense.household_id
INNER JOIN expense_window ON expense_window.household_id = household.pkid
WHERE
    fixed_expense.pkid = @fixed_expense_pkid AND
    expense_window.paid_date IS NULL;

