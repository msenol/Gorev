package gorev

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gocYollari answers the up migrations of the repository, the first version first
func gocYollari(t *testing.T) []string {
	t.Helper()

	yollar, err := filepath.Glob("../../internal/veri/migrations/*.up.sql")
	require.NoError(t, err)
	return yollar
}

// goclerKadar copies the up migrations of the repository, from the first to the version
// named, into a directory of its own and answers the path of the directory
func goclerKadar(t *testing.T, son int) string {
	t.Helper()

	// The names sort by their version numbers, which run from 1 without a gap (TestMigrationsFS)
	kaynak := gocYollari(t)
	require.GreaterOrEqual(t, len(kaynak), son)

	dir := t.TempDir()
	for _, yol := range kaynak[:son] {
		icerik, err := os.ReadFile(yol)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.Base(yol)), icerik, 0644))
	}
	return dir
}

// tabloVar says whether the database holds a table
func tabloVar(t *testing.T, db *sql.DB, ad string) bool {
	t.Helper()

	var n int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", ad).Scan(&n))
	return n > 0
}

// kayitliGocler answers how many migrations the database records, and the last of them
func kayitliGocler(t *testing.T, db *sql.DB) (adet int, son int) {
	t.Helper()

	require.NoError(t, db.QueryRow("SELECT COUNT(*), MAX(version) FROM schema_migrations").Scan(&adet, &son))
	return adet, son
}

// A database which holds its tables but lost the records of its migrations, the case the
// repair of the migration state is for, opens again at every version it can be at. The
// repair records the migrations which cannot run twice, and the runner applies the others
// once more without harm
func TestADatabaseWhichLostItsMigrationRecordsOpensAgain(t *testing.T) {
	setupTestI18n()
	sonuncu := len(gocYollari(t))

	// Every version a database can be at, from the first migration to the last
	for son := 1; son <= sonuncu; son++ {
		t.Run(fmt.Sprintf("version %d", son), func(t *testing.T) {
			dbYolu := filepath.Join(t.TempDir(), "gorev.db")
			vy, err := YeniVeriYoneticiWithMigrationsFS(dbYolu, os.DirFS(goclerKadar(t, son)))
			require.NoError(t, err)

			// Migration 000010 makes the search table which nothing reads, and migration
			// 000018 drops it
			assert.Equal(t, son >= 10 && son <= 17, tabloVar(t, vy.db, "gorevler_search"))

			// The records are lost; the database keeps everything else
			_, err = vy.db.Exec("DELETE FROM schema_migrations")
			require.NoError(t, err)
			require.NoError(t, vy.Kapat())

			vy, err = YeniVeriYoneticiWithMigrationsFS(dbYolu, veri.MigrationsFS())
			require.NoError(t, err)
			defer func() { _ = vy.Kapat() }()

			adet, kayitliSon := kayitliGocler(t, vy.db)
			assert.Equal(t, sonuncu, adet)
			assert.Equal(t, sonuncu, kayitliSon)
			assert.Equal(t, sonuncu < 18, tabloVar(t, vy.db, "gorevler_search"))
		})
	}
}

// A migration which fails halfway leaves nothing behind: the statements before the one
// that failed are undone, its record is not written, and the next start runs it again
func TestAFailedMigrationLeavesTheDatabaseWhereItWas(t *testing.T) {
	setupTestI18n()
	dir := goclerKadar(t, 1)
	yarim := filepath.Join(dir, "000002_yarim.up.sql")
	require.NoError(t, os.WriteFile(yarim, []byte(`
CREATE TABLE yarim (id INTEGER);
INSERT INTO yarim VALUES (1);
THIS IS NOT SQL;
`), 0644))

	dbYolu := filepath.Join(t.TempDir(), "gorev.db")
	_, err := YeniVeriYoneticiWithMigrationsFS(dbYolu, os.DirFS(dir))
	require.ErrorContains(t, err, "2")

	db, err := sql.Open("sqlite", dbYolu)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	assert.False(t, tabloVar(t, db, "yarim"), "the table of the failed migration stays behind")
	adet, son := kayitliGocler(t, db)
	assert.Equal(t, 1, adet)
	assert.Equal(t, 1, son)

	// The migration repaired, the next start runs it
	require.NoError(t, os.WriteFile(yarim, []byte("CREATE TABLE yarim (id INTEGER);"), 0644))
	vy, err := YeniVeriYoneticiWithMigrationsFS(dbYolu, os.DirFS(dir))
	require.NoError(t, err)
	defer func() { _ = vy.Kapat() }()

	assert.True(t, tabloVar(t, vy.db, "yarim"))
	adet, son = kayitliGocler(t, vy.db)
	assert.Equal(t, 2, adet)
	assert.Equal(t, 2, son)
}

// A database is not opened where no migration is found: a directory which holds none and a
// directory which is not there are refused by name, and the database is left as it was
func TestADatabaseIsNotOpenedWithoutMigrations(t *testing.T) {
	setupTestI18n()

	for _, tt := range []struct{ name, gocler string }{
		{"a directory which holds none", t.TempDir()},
		{"a directory which is not there", filepath.Join(t.TempDir(), "missing")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dbYolu := filepath.Join(t.TempDir(), "gorev.db")

			_, err := YeniVeriYoneticiWithMigrationsFS(dbYolu, os.DirFS(tt.gocler))

			assert.EqualError(t, err, i18n.T("error.migrationFailed", map[string]interface{}{
				"Error": i18n.T("error.migrationFilesNotFound", map[string]interface{}{"Path": "migrations"}),
			}))

			// Nothing was written: no table of a task, and no record of a migration
			db, err := sql.Open("sqlite", dbYolu)
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			assert.False(t, tabloVar(t, db, "gorevler"))
			assert.False(t, tabloVar(t, db, "schema_migrations"))
		})
	}
}

// A subtask whose parent was deleted kept the ID of a parent which is gone, and no list
// showed it any more. Migration 000019 makes such a task a root task again
func TestASubtaskWhoseParentIsGoneBecomesARootTask(t *testing.T) {
	ctx := context.Background()
	dbYolu := filepath.Join(t.TempDir(), "gorev.db")
	vy, err := YeniVeriYoneticiWithMigrationsFS(dbYolu, os.DirFS(goclerKadar(t, 18)))
	require.NoError(t, err)

	now := time.Now()
	parent := &Gorev{ID: "giden-parent", Title: "Üst görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, CreatedAt: now, UpdatedAt: now}
	alt := &Gorev{ID: "kalan-alt", Title: "Alt görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, ParentID: parent.ID, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, vy.GorevKaydet(ctx, parent))
	require.NoError(t, vy.GorevKaydet(ctx, alt))

	// The deletion the REST API made until now: the task and its links, and nothing else
	require.NoError(t, vy.GorevSil(ctx, parent.ID))
	require.NoError(t, vy.Kapat())

	vy, err = YeniVeriYoneticiWithMigrationsFS(dbYolu, veri.MigrationsFS())
	require.NoError(t, err)
	defer func() { _ = vy.Kapat() }()

	alt, err = vy.GorevGetir(ctx, alt.ID)
	require.NoError(t, err)
	assert.Empty(t, alt.ParentID)
}
