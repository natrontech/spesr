-- name: ListExpenseTypes :many
-- The types the user has most expenses of come first
SELECT t.id, t.name, t.unit
FROM expense_types t
LEFT JOIN expenses e ON e.expense_type_id = t.id AND e.user_id = sqlc.arg(user_id)
GROUP BY t.id
ORDER BY COUNT(e.id) DESC, t.name COLLATE NOCASE;

-- name: GetExpenseType :one
SELECT * FROM expense_types WHERE id = sqlc.arg(id);

-- name: CreateExpenseType :one
INSERT INTO expense_types (id, name, unit) VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(unit)) RETURNING *;

-- name: UpdateExpenseType :one
-- The unit is fixed once expenses use the type, since their amounts are in it
UPDATE expense_types SET name = sqlc.arg(name), unit = sqlc.arg(unit)
WHERE expense_types.id = sqlc.arg(id) AND (expense_types.unit = sqlc.arg(unit) OR NOT EXISTS (SELECT 1 FROM expenses e WHERE e.expense_type_id = expense_types.id))
RETURNING *;
