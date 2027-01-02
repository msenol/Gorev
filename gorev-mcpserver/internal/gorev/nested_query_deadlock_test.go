package gorev

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const deadlockProje = "Kilitlenme Test Projesi"

// TestConcurrentReadsDoNotDeadlock guards the reads that look tasks up per row
// (tags, project name, task details). A lookup needs a connection of its own, so
// it must not run while the read's cursor still holds one: once every pooled
// connection is held by an open cursor, the lookups wait forever.
func TestConcurrentReadsDoNotDeadlock(t *testing.T) {
	assertTagsLoaded := func(t *testing.T, tasks []*Gorev) {
		t.Helper()
		for _, task := range tasks {
			assert.NotEmpty(t, task.Tags, "task %s should carry its tags", task.ID)
		}
	}

	tests := []struct {
		name      string
		wantTasks int
		check     func(t *testing.T, tasks []*Gorev)
		read      func(vy *VeriYonetici, root *Gorev) ([]*Gorev, error)
	}{
		{
			name:      "GorevleriGetir",
			wantTasks: 4,
			check: func(t *testing.T, tasks []*Gorev) {
				t.Helper()
				assertTagsLoaded(t, tasks)
				for _, task := range tasks {
					assert.Equal(t, deadlockProje, task.ProjeName, "task %s should carry its project name", task.ID)
				}
			},
			read: func(vy *VeriYonetici, _ *Gorev) ([]*Gorev, error) {
				return vy.GorevleriGetir(context.Background(), "", "", "")
			},
		},
		{
			name:      "AltGorevleriGetir",
			wantTasks: 2,
			check:     assertTagsLoaded,
			read: func(vy *VeriYonetici, root *Gorev) ([]*Gorev, error) {
				return vy.AltGorevleriGetir(context.Background(), root.ID)
			},
		},
		{
			name:      "performFTSSearch",
			wantTasks: 1,
			check:     assertTagsLoaded,
			read: func(vy *VeriYonetici, _ *Gorev) ([]*Gorev, error) {
				db, err := vy.GetDB()
				if err != nil {
					return nil, err
				}
				results, err := NewSearchEngine(vy, db).performFTSSearch(context.Background(), SearchOptions{Query: "grandchild", MaxResults: 50})
				if err != nil {
					return nil, err
				}
				tasks := make([]*Gorev, 0, len(results))
				for _, result := range results {
					tasks = append(tasks, result.Task)
				}
				return tasks, nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vy := openFileVeriYonetici(t)
			root := seedNestedLookupData(t, vy)
			read := func() ([]*Gorev, error) { return tt.read(vy, root) }

			// Several times the pool size, so that open cursors take every connection
			runConcurrently(t, 5*maxOpenConns, read)

			// The lookups still have to be done after the cursor is closed
			tasks, err := read()
			require.NoError(t, err)
			assert.Len(t, tasks, tt.wantTasks)
			tt.check(t, tasks)
		})
	}
}

// runConcurrently calls op from count goroutines at the same time and fails the
// test when a call errors or does not return within a generous time limit.
func runConcurrently(t *testing.T, count int, op func() ([]*Gorev, error)) {
	t.Helper()

	start := make(chan struct{})
	results := make(chan error, count)
	for i := 0; i < count; i++ {
		go func() {
			<-start
			_, err := op()
			results <- err
		}()
	}
	close(start)

	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()
	for i := 0; i < count; i++ {
		select {
		case err := <-results:
			if err != nil {
				t.Errorf("read %d returned an error: %v", i, err)
			}
		case <-timeout.C:
			t.Fatalf("only %d of %d reads returned: every pooled connection is held by an open cursor", i, count)
		}
	}
}

// openFileVeriYonetici opens a workspace database on disk, as in real use, so that
// every pooled connection works on the same database. The database is closed when
// the test ends.
func openFileVeriYonetici(t *testing.T) *VeriYonetici {
	t.Helper()
	return openVeriYoneticiAt(t, filepath.Join(t.TempDir(), "gorev.db"))
}

// openVeriYoneticiAt opens the database at path, with every migration of the files,
// and closes it when the test ends
func openVeriYoneticiAt(t *testing.T, path string) *VeriYonetici {
	t.Helper()

	vy, err := YeniVeriYoneticiWithMigrationsFS(path, veri.MigrationsFS())
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vy.Kapat())
	})
	return vy
}

// seedNestedLookupData stores a project holding a tagged root task, two tagged
// children and a tagged grandchild, so that each read returns rows that need the
// per-row lookups.
func seedNestedLookupData(t *testing.T, vy *VeriYonetici) *Gorev {
	t.Helper()
	ctx := context.Background()

	proje := &Proje{
		ID:        uuid.New().String(),
		Name:      deadlockProje,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, vy.ProjeKaydet(ctx, proje))

	etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, []string{"regresyon"})
	require.NoError(t, err)
	require.Len(t, etiketler, 1)

	kaydet := func(parentID, baslik string) *Gorev {
		gorev := &Gorev{
			ID:          uuid.New().String(),
			Title:       baslik,
			Description: "per-row lookup data",
			Status:      constants.TaskStatusPending,
			Priority:    "orta",
			ProjeID:     proje.ID,
			ParentID:    parentID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		require.NoError(t, vy.GorevKaydet(ctx, gorev))
		require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, gorev.ID, etiketler))
		return gorev
	}

	root := kaydet("", "root task")
	ilkCocuk := kaydet(root.ID, "child 1")
	kaydet(root.ID, "child 2")
	kaydet(ilkCocuk.ID, "grandchild")

	return root
}
