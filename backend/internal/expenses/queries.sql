-- name: ListExpenses :many
-- Empty filters match everything
SELECT
    e.id, e.date, e.description, e.amount, e.currency, e.amount_chf, e.company_card,
    e.user_id, u.name AS user_name, u.entra_object_id AS user_object_id,
    e.customer_id, c.name AS customer_name,
    e.expense_type_id, t.name AS expense_type_name, t.unit,
    e.receipt_id, r.filename AS receipt_filename, r.content_type AS receipt_content_type
FROM expenses e
JOIN users u ON u.id = e.user_id
JOIN customers c ON c.id = e.customer_id
JOIN expense_types t ON t.id = e.expense_type_id
LEFT JOIN receipts r ON r.id = e.receipt_id
WHERE (CAST(sqlc.arg(user_id) AS TEXT) = '' OR e.user_id = sqlc.arg(user_id))
  AND (CAST(sqlc.arg(from_date) AS TEXT) = '' OR e.date >= sqlc.arg(from_date))
  AND (CAST(sqlc.arg(to_date) AS TEXT) = '' OR e.date <= sqlc.arg(to_date))
ORDER BY e.date, e.created_at;

-- name: GetExpenseDate :one
SELECT date FROM expenses WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: CreateExpense :exec
INSERT INTO expenses (id, user_id, customer_id, expense_type_id, date, description, amount, currency, amount_chf, company_card, receipt_id, created_at, updated_at)
VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(customer_id), sqlc.arg(expense_type_id), sqlc.arg(date), sqlc.arg(description),
    sqlc.arg(amount), sqlc.narg(currency), sqlc.narg(amount_chf), sqlc.arg(company_card), sqlc.narg(receipt_id), sqlc.arg(now), sqlc.arg(now)
);

-- name: UpdateExpense :execrows
UPDATE expenses SET
    customer_id = sqlc.arg(customer_id), expense_type_id = sqlc.arg(expense_type_id), date = sqlc.arg(date), description = sqlc.arg(description),
    amount = sqlc.arg(amount), currency = sqlc.narg(currency), amount_chf = sqlc.narg(amount_chf), company_card = sqlc.arg(company_card),
    receipt_id = sqlc.narg(receipt_id), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: DeleteExpense :execrows
DELETE FROM expenses WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);
