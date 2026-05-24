-- migrate:up
CREATE TABLE expense_category (
    -- db primary key
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    -- GUID via ksid
    guid BIGINT NOT NULL,

    -- the household that this expense category is associated with
    household_id BIGINT NOT NULL,
    
    -- the name of the category
    name VARCHAR(20) NOT NULL,

    -- human readable description for this category
    description VARCHAR(80) NOT NULL DEFAULT '',

    -- a color associated with this category
    color VARCHAR(7) NOT NULL DEFAULT '#000000',
    
    PRIMARY KEY (pkid),
    UNIQUE (guid),
    FOREIGN KEY (household_id) REFERENCES household(pkid) ON DELETE CASCADE
);

-- migrate:down
DROP TABLE expense_category;
