
-- name: HouseholdCreate :one
INSERT INTO household (guid, name)
VALUES (@guid, @name)
RETURNING *;

-- name: HouseholdUpdateByGuid :exec
UPDATE household
SET
    name = @name
WHERE
    guid = @guid;

-- name: HouseholdDeleteByGuid :exec
DELETE FROM household
WHERE
    guid = @guid;

-- name: HouseholdMemberCreate :exec
INSERT INTO household_members (household_id, user_id)
VALUES (
    @household_pkid,
    (SELECT pkid FROM app_user WHERE app_user.uid = @user_id)
);

-- name: HouseholdGetAllByUserID :many
SELECT household.*
FROM household_members
INNER JOIN household ON household.pkid = household_members.household_id
INNER JOIN app_user ON app_user.pkid = household_members.user_id
WHERE
    app_user.uid = @user_id;

-- name: HouseholdGetByGuid :one
SELECT *
FROM household
WHERE
    guid = @guid;

