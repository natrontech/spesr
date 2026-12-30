-- +goose Up
-- The contact in bexio a customer is synced from, which is empty for those people added and those that left bexio
ALTER TABLE customers ADD COLUMN bexio_id INTEGER;

CREATE UNIQUE INDEX customers_bexio_idx ON customers (bexio_id);

-- Holds a single row while bexio is connected
CREATE TABLE bexio_connection (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    refresh_token TEXT NOT NULL,
    synced_at INTEGER NOT NULL
);
