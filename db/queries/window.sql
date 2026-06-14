
-- name: ExpenseWindowCreateWithHouseholdGuid :one
INSERT INTO expense_window (guid, household_id, start_date)
VALUES (
    @guid,
    (SELECT pkid FROM household WHERE household.guid = @household_guid),
    @start_date
)
RETURNING *;

-- name: ExpenseWindowCreateWithHouseholdPK :one
INSERT INTO expense_window (guid, household_id, start_date)
VALUES (
    @guid,
    @household_pkid,
    @start_date
)
RETURNING *;

-- name: ExpenseWindowUpdate :exec
UPDATE expense_window
SET
    paid_date = @paid_date
WHERE
    guid = @guid;

-- name: ExpenseWindowGetAllByHouseholdGuid :many
SELECT expense_window.*
FROM expense_window
INNER JOIN household ON expense_window.household_id = household.pkid
WHERE
    household.guid = @household_guid
ORDER BY expense_window.start_date DESC NULLS FIRST;

-- name: ExpenseWindowGetAllByHouseholdPkid :many
SELECT expense_window.*
FROM expense_window
WHERE
    expense_window.household_id = @household_pkid
ORDER BY expense_window.start_date DESC NULLS FIRST
LIMIT @max_count;

-- name: ExpenseWindowGetByHouseholdGuidAndDateContaining :one
SELECT expense_window.*
FROM expense_window
INNER JOIN household ON expense_window.household_id = household.pkid
WHERE
    household.guid = @household_guid AND
    expense_window.start_date <= @date AND
    COALESCE(expense_window.paid_date, '9999-12-31') > @date;

-- name: ExpenseWindowGetByHouseholdGuidAndUnpaid :one
SELECT expense_window.*
FROM expense_window
INNER JOIN household ON expense_window.household_id = household.pkid
WHERE
    household.guid = @household_guid AND
    expense_window.paid_date IS NULL;

-- name: ExpenseWindowGetByHouseholdPkidAndUnpaid :one
SELECT expense_window.*
FROM expense_window
WHERE
    household_id = @household_pkid AND
    paid_date IS NULL;

-- name: ExpenseWindowGetByGUID :one
SELECT *
FROM expense_window
WHERE
    guid = @guid;

