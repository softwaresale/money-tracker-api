-- migrate:up
CREATE TABLE app_user (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    uid VARCHAR(80) NOT NULL,
    family_name VARCHAR(40) NOT NULL DEFAULT '',
    given_name VARCHAR(80) NOT NULL DEFAULT '',

    PRIMARY KEY(pkid),
    UNIQUE (uid)
);

-- migrate:down
DROP TABLE app_user;
