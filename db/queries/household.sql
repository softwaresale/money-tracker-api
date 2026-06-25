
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

-- name: HouseholdGetAllMembersByHouseholdGuid :many
SELECT app_user.*
FROM household_members
INNER JOIN household ON household.pkid = household_members.household_id
INNER JOIN app_user ON app_user.pkid = household_members.user_id
WHERE
    household.guid = @household_guid;

-- name: HouseholdGetAllMembersByHouseholdPkid :many
SELECT app_user.*
FROM household_members
INNER JOIN app_user ON app_user.pkid = household_members.user_id
WHERE
    household_members.household_id = @household_pkid;

-- name: HouseholdGetByGuid :one
SELECT *
FROM household
WHERE
    guid = @guid;

