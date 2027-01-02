package gorev

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMemoryDatabaseIsSharedByThePool holds two pooled connections open at
// once: the table created on the first must be visible on the second. A
// plain ":memory:" database gives every connection a database of its own,
// so the second connection sees an empty database instead.
func TestMemoryDatabaseIsSharedByThePool(t *testing.T) {
	vy, err := YeniVeriYonetici(":memory:")
	require.NoError(t, err)
	defer func() { _ = vy.Kapat() }()

	ctx := context.Background()
	first, err := vy.db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = first.Close() }()

	second, err := vy.db.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = second.Close() }()

	_, err = first.ExecContext(ctx, "CREATE TABLE shared_probe (id INTEGER)")
	require.NoError(t, err)

	var name string
	err = second.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'shared_probe'").Scan(&name)
	require.NoError(t, err)
	assert.Equal(t, "shared_probe", name)
}

// TestMemoryDatabaseInstancesAreIsolated: two managers opened on ":memory:"
// do not share a database with each other.
func TestMemoryDatabaseInstancesAreIsolated(t *testing.T) {
	ctx := context.Background()

	a, err := YeniVeriYonetici(":memory:")
	require.NoError(t, err)
	defer func() { _ = a.Kapat() }()

	b, err := YeniVeriYonetici(":memory:")
	require.NoError(t, err)
	defer func() { _ = b.Kapat() }()

	_, err = a.db.ExecContext(ctx, "CREATE TABLE only_on_a (id INTEGER)")
	require.NoError(t, err)

	var name string
	err = b.db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'only_on_a'").Scan(&name)
	require.ErrorIs(t, err, sql.ErrNoRows)
}
