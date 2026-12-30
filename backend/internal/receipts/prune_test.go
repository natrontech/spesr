package receipts

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/natrontech/spesr/backend/internal/database"
)

func TestPruneOnlyDeletesOldUnattachedReceipts(t *testing.T) {
	dir := t.TempDir()
	db, err := database.Open(t.Context(), filepath.Join(dir, "spesr.db"))
	require.NoError(t, err)
	defer db.Close()
	exec := func(query string, args ...any) {
		_, err := db.ExecContext(t.Context(), query, args...)
		require.NoError(t, err)
	}
	exec("INSERT INTO users VALUES ('u', 'oid', '', ''); INSERT INTO customers (id, name) VALUES ('c', ''); INSERT INTO expense_types VALUES ('t', '', 'km')")
	add := func(id string, age time.Duration) {
		exec("INSERT INTO receipts VALUES (?, 'u', '', 'image/jpeg', 1, ?)", id, time.Now().Add(-age).UnixMilli())
		require.NoError(t, os.WriteFile(filepath.Join(dir, id), []byte("x"), 0o600))
	}
	add("fresh", 23*time.Hour)
	add("old", 25*time.Hour)
	add("attached", 25*time.Hour)
	exec("INSERT INTO expenses VALUES ('e', 'u', 'c', 't', '2026-07-01', '', 1, NULL, NULL, 0, 'attached', 0, 0)")

	New(db, dir).pruneOnce(context.Background())
	assert.FileExists(t, filepath.Join(dir, "fresh"))
	assert.FileExists(t, filepath.Join(dir, "attached"))
	assert.NoFileExists(t, filepath.Join(dir, "old"))
	var left int
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM receipts").Scan(&left))
	assert.Equal(t, 2, left)
}
