-- migrate:up

CREATE TABLE expense_window (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    guid BIGINT NOT NULL,

    -- the household this expense window belongs to
    household_id BIGINT NOT NULL,

    -- when this window starts
    start_date DATE NOT NULL,

    -- when this window ended because people paid each other back
    paid_date DATE DEFAULT NULL,

    PRIMARY KEY (pkid),
    UNIQUE(guid),
    FOREIGN KEY (household_id) REFERENCES household(pkid)
);

CREATE TABLE expense (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    guid BIGINT NOT NULL,

    -- date variable expense was made on
    paid_on DATE NOT NULL,

    -- the expense window that this expense belongs to
    window_id BIGINT NOT NULL,
    
    -- the category that this expense is under
    category_id BIGINT,

    -- the user that logged this expense
    created_by BIGINT NOT NULL,

    -- description of this expense
    description VARCHAR(40) NOT NULL,

    -- the amount of money this transaction was
    amount_dollars INT NOT NULL,
    amount_cents INT NOT NULL DEFAULT 0,

    PRIMARY KEY (pkid),
    UNIQUE (guid),
    FOREIGN KEY (window_id) REFERENCES expense_window(pkid) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES expense_category(pkid) ON DELETE SET NULL,
    FOREIGN KEY (created_by) REFERENCES app_user(pkid) ON DELETE SET NULL
);

CREATE TABLE fixed_expense (
    pkid BIGINT GENERATED ALWAYS AS IDENTITY,
    guid BIGINT NOT NULL,

    category_id BIGINT,

    -- description
    description VARCHAR(40) NOT NULL,

    -- who usually pays this expense
    default_paid_by BIGINT NOT NULL,
    
    amount_dollars INT NOT NULL,
    amount_cents INT NOT NULL,

    PRIMARY KEY (pkid),
    UNIQUE (guid),
    FOREIGN KEY (category_id) REFERENCES expense_category(pkid) ON DELETE SET NULL,
    FOREIGN KEY (default_paid_by) REFERENCES app_user(pkid) ON DELETE CASCADE
);

CREATE TABLE fixed_expense_instance (
    -- the fixed expense tied to this window
    fixed_expense_id BIGINT NOT NULL,
    -- the window that this is associated with
    window_id BIGINT NOT NULL,

    -- who paid
    paid_by BIGINT NOT NULL,

    PRIMARY KEY (fixed_expense_id, window_id),
    FOREIGN KEY (fixed_expense_id) REFERENCES fixed_expense(pkid) ON DELETE CASCADE,
    FOREIGN KEY (window_id) REFERENCES expense_window(pkid) ON DELETE CASCADE,
    FOREIGN KEY (paid_by) REFERENCES app_user(pkid) ON DELETE CASCADE
);

-- migrate:down
DROP TABLE expense;
DROP TABLE expense_window;
DROP TABLE fixed_expense;
DROP TABLE fixed_expense_instance;
