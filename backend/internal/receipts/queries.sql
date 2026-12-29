-- name: CreateReceipt :one
INSERT INTO receipts (id, user_id, filename, content_type, size, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(filename), sqlc.arg(content_type), sqlc.arg(size), sqlc.arg(created_at))
RETURNING *;

-- name: GetReceipt :one
SELECT * FROM receipts WHERE id = sqlc.arg(id);

-- name: DeleteUnattachedReceipts :many
DELETE FROM receipts
WHERE receipts.created_at < sqlc.arg(before) AND NOT EXISTS (SELECT 1 FROM expenses e WHERE e.receipt_id = receipts.id)
RETURNING id;
