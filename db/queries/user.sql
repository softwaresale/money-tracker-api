
-- name: HouseholdCreate :exec
INSERT INTO household (guid, name)
VALUES (@guid, @name);

-- name: HouseholdUpdate :exec
UPDATE household
SET
    name = @name
WHERE
    guid = @guid;

-- name: HouseholdDelete :exec
DELETE FROM household
WHERE
    guid = @guid;

-- name: HouseholdMemberCreate :exec
INSERT INTO household_members (household_id, user_id)
VALUES (
    (SELECT pkid FROM household WHERE guid = @household_guid),
    (SELECT pkid FROM app_user WHERE uid = @user_id)
);

-- name: HouseholdGetAllByUser :many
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

