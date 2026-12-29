-- +goose Up
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    entra_object_id TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL,
    name TEXT NOT NULL
);

CREATE TABLE customers (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE expense_types (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    unit TEXT NOT NULL CHECK (unit IN ('CHF', 'km'))
);

CREATE TABLE receipts (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users (id),
    filename TEXT NOT NULL,
    content_type TEXT NOT NULL CHECK (content_type IN ('image/jpeg', 'application/pdf')),
    size INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    UNIQUE (id, user_id)
);

-- Amounts are whole hundredths of the currency, or of a kilometre for expenses without one
CREATE TABLE expenses (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users (id),
    customer_id TEXT NOT NULL REFERENCES customers (id),
    expense_type_id TEXT NOT NULL REFERENCES expense_types (id),
    date TEXT NOT NULL,
    description TEXT NOT NULL,
    amount INTEGER NOT NULL,
    currency TEXT,
    amount_chf INTEGER,
    company_card BOOLEAN NOT NULL,
    receipt_id TEXT UNIQUE,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    CHECK ((currency IS NULL) = (amount_chf IS NULL)),
    -- An expense only takes a receipt its own user uploaded
    FOREIGN KEY (receipt_id, user_id) REFERENCES receipts (id, user_id)
);

CREATE INDEX expenses_date_idx ON expenses (date);
CREATE INDEX expenses_user_idx ON expenses (user_id, date);
CREATE INDEX expenses_customer_idx ON expenses (customer_id);
CREATE INDEX expenses_type_idx ON expenses (expense_type_id);
