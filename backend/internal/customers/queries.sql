-- name: ListCustomers :many
-- The customers the user has most expenses for come first
SELECT c.id, c.name
FROM customers c
LEFT JOIN expenses e ON e.customer_id = c.id AND e.user_id = sqlc.arg(user_id)
GROUP BY c.id
ORDER BY COUNT(e.id) DESC, c.name COLLATE NOCASE;

-- name: CreateCustomer :one
INSERT INTO customers (id, name) VALUES (sqlc.arg(id), sqlc.arg(name)) RETURNING *;

-- name: RenameCustomer :one
UPDATE customers SET name = sqlc.arg(name) WHERE id = sqlc.arg(id) RETURNING *;
