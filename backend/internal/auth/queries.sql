-- name: GetUserByObjectID :one
SELECT * FROM users WHERE entra_object_id = sqlc.arg(entra_object_id);

-- name: UpsertUser :one
INSERT INTO users (id, entra_object_id, email, name)
VALUES (sqlc.arg(id), sqlc.arg(entra_object_id), sqlc.arg(email), sqlc.arg(name))
ON CONFLICT (entra_object_id) DO UPDATE SET email = excluded.email, name = excluded.name
RETURNING *;

-- name: ListUsers :many
SELECT * FROM users ORDER BY name COLLATE NOCASE;
