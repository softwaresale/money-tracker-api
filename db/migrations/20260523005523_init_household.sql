-- migrate:up
CREATE TABLE household (
    -- primary key
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    -- globally unqiue ID provided by ksid algorithm
    guid BIGINT NOT NULL,
    -- human readable name for a household
    name VARCHAR(40) NOT NULL DEFAULT '',

    PRIMARY KEY(pkid),
    UNIQUE(guid)
);

CREATE TABLE household_members (
    household_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,

    PRIMARY KEY (household_id, user_id),
    FOREIGN KEY (household_id) REFERENCES household(pkid) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES app_user(pkid) ON DELETE CASCADE
);

-- migrate:down
DROP TABLE household_members;
DROP TABLE household;
