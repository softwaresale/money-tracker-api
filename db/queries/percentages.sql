
-- name: DefaultPercentageCreateWithHouseholdPKID :one
INSERT INTO household_default_percentage (household_id, user_id, percentage)
VALUES (
    @household_pkid,
    @user_pkid,
    @percentage
)
RETURNING pkid;

-- name: ExpenseCategoryPercentageCreateWithCategoryGUID :one
INSERT INTO expense_category_percentage (category_id, user_id, percentage)
VALUES (
    (SELECT pkid FROM expense_category WHERE expense_category.guid = @category_guid),
    (SELECT pkid FROM app_user WHERE app_user.uid = @user_id),
    @percentage
)
RETURNING pkid;

-- name: ExpenseCategoryPercentageGetByCategoryPKIDWithUser :many
SELECT sqlc.embed(expense_category_percentage), sqlc.embed(app_user)
FROM expense_category_percentage
INNER JOIN app_user ON app_user.pkid = expense_category_percentage.user_id
WHERE
    category_id = @category_pkid;

-- name: ExpenseCategoryUpdatePercentageByUIDAndCategoryGUID :exec
UPDATE expense_category_percentage
SET
    percentage = @percentage
WHERE
    user_id = (SELECT pkid FROM app_user WHERE app_user.uid = @user_id) AND
    category_id = (SELECT pkid FROM expense_category WHERE expense_category.guid = @category_guid);

-- name: ExpenseCategoryPercentageCreateDefaultByCategoryPKID :exec
INSERT INTO expense_category_percentage (category_id, user_id, percentage)
SELECT expense_category.pkid, household_default_percentage.user_id, household_default_percentage.percentage
FROM expense_category
INNER JOIN household_default_percentage ON household_default_percentage.household_id = expense_category.household_id
WHERE
    expense_category.pkid = @expense_category_pkid;

