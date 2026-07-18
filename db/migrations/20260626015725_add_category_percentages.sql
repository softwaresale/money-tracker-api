-- migrate:up
CREATE TABLE expense_category_percentage (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,

    -- which category this split belongs to
    category_id BIGINT NOT NULL,

    -- the user responsible for this proportion
    user_id BIGINT NOT NULL,

    -- the proportion that this user is responsible for paying for this category
    percentage DECIMAL(5, 2) NOT NULL,

    FOREIGN KEY (category_id) REFERENCES expense_category(pkid) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES app_user(pkid) ON DELETE CASCADE
);

CREATE TABLE household_default_percentage (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,

    -- which household this is the default for
    household_id BIGINT NOT NULL,

    -- which user
    user_id BIGINT NOT NULL,

    -- default percentage this user is responsible for
    percentage DECIMAL(5, 2) NOT NULL,

    FOREIGN KEY (household_id) REFERENCES household(pkid) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES app_user(pkid) ON DELETE CASCADE
);

-- migrate:down
DROP TABLE expense_category_percentage;
DROP TABLE household_default_percentage;
