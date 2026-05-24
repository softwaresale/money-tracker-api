
-- name: ExpenseCreate :exec
INSERT INTO expense (guid, paid_on, household_id, category_id, created_by, description, amount_dollars, amount_cents)
VALUES (
    @expense_guid,
    @paid_on,
    (SELECT pkid FROM household        WHERE household.guid = @household_guid),
    (SELECT pkid FROM expense_category WHERE expense_category.guid = @category_guid),
    (SELECT pkid FROM app_user         WHERE app_user.uid = @created_by_uid),
    @description,
    @amount_dollars,
    @amount_cents  
);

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
