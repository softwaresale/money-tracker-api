
-- name: AppUserCreate :one
INSERT INTO app_user (uid, family_name, given_name)
VALUES (@uid, @family_name, @given_name)
RETURNING pkid;
