-- name: ListCustomers :many
-- The customers the user has most expenses for come first
SELECT sqlc.embed(c), EXISTS (SELECT 1 FROM expenses WHERE customer_id = c.id) AS used
FROM customers c
LEFT JOIN expenses e ON e.customer_id = c.id AND e.user_id = sqlc.arg(user_id)
GROUP BY c.id
ORDER BY COUNT(e.id) DESC, c.name COLLATE NOCASE;

-- name: CreateCustomer :one
INSERT INTO customers (id, name) VALUES (sqlc.arg(id), sqlc.arg(name)) RETURNING *;

-- name: RenameCustomer :one
UPDATE customers SET name = sqlc.arg(name) WHERE id = sqlc.arg(id) RETURNING *;

-- name: MoveExpenses :exec
UPDATE expenses SET customer_id = sqlc.arg(move_to), updated_at = sqlc.arg(now) WHERE customer_id = sqlc.arg(id);

-- name: DeleteCustomer :execrows
DELETE FROM customers WHERE id = sqlc.arg(id);

-- name: UnlinkMissingCustomers :exec
UPDATE customers SET bexio_id = NULL WHERE bexio_id NOT IN (sqlc.slice(bexio_ids));

-- name: LinkCustomerByName :exec
-- Links a customer without a contact to the one of the same name, unless the contact already has a customer
UPDATE customers SET bexio_id = sqlc.arg(bexio_id)
WHERE id = (SELECT c.id FROM customers c WHERE c.bexio_id IS NULL AND c.name = sqlc.arg(name) COLLATE NOCASE LIMIT 1)
    AND NOT EXISTS (SELECT 1 FROM customers c WHERE c.bexio_id = sqlc.arg(bexio_id));

-- name: UpsertBexioCustomer :exec
INSERT INTO customers (id, name, bexio_id) VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(bexio_id))
ON CONFLICT (bexio_id) DO UPDATE SET name = excluded.name;

-- name: GetBexioConnection :one
SELECT * FROM bexio_connection;

-- name: SaveBexioConnection :exec
INSERT INTO bexio_connection (id, refresh_token, synced_at) VALUES (1, sqlc.arg(refresh_token), sqlc.arg(synced_at))
ON CONFLICT (id) DO UPDATE SET refresh_token = excluded.refresh_token, synced_at = excluded.synced_at;

-- name: DeleteBexioConnection :exec
DELETE FROM bexio_connection;
