-- migrate:up
ALTER TABLE fixed_expense
ADD COLUMN household_id BIGINT NOT NULL;

ALTER TABLE fixed_expense
ADD CONSTRAINT household_foreign_key FOREIGN KEY (household_id) REFERENCES household(pkid) ON DELETE CASCADE;

-- migrate:down
ALTER TABLE fixed_expense
DROP COLUMN household_id;

ALTER TABLE fixed_expense
DROP CONSTRAINT household_foreign_key;
