
-- name: ExpenseCategoryCreate :one
INSERT INTO expense_category (guid, household_id, name, description, color)
VALUES (
    @guid,
    (SELECT pkid FROM household WHERE household.guid = @household_guid),
    @name,
    @description,
    @color
)
RETURNING pkid;

-- name: ExpenseCategoryUpdate :exec
UPDATE expense_category
SET
    name = @name,
    description = @description,
    color = @color
WHERE
    guid = @guid;

-- name: ExpenseCategoryDelete :exec
DELETE FROM expense_category WHERE (guid = @guid);

-- name: ExpenseCategoryGetAllForHouseholdByGuid :many
SELECT expense_category.*
FROM expense_category
INNER JOIN household ON household.pkid = expense_category.household_id
WHERE
    household.guid = @household_guid;

-- name: ExpenseCategorygetByGuid :one
SELECT *
FROM expense_category
WHERE
    guid = @guid;
