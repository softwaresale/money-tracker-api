-- migrate:up
CREATE VIEW expense_window_user_expenses AS
SELECT expense_window.pkid AS expense_window_pkid, created_by AS user_id, category_id, amount_dollars, amount_cents
FROM expense
INNER JOIN expense_window ON expense_window.pkid = expense.window_id

UNION ALL

SELECT
    expense_window.pkid AS expense_window_pkid,
    fixed_expense_instance.paid_by AS user_id,
    fixed_expense.category_id,
    fixed_expense.amount_dollars,
    fixed_expense.amount_cents
FROM fixed_expense_instance
INNER JOIN fixed_expense ON fixed_expense.pkid = fixed_expense_instance.fixed_expense_id
INNER JOIN expense_window ON expense_window.pkid = fixed_expense_instance.window_id;

-- migrate:down
DROP VIEW expense_window_user_expenses;
