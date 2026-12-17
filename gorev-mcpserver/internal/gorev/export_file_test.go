package gorev

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// awkwardTexts holds what a hand-written line of CSV breaks on: a comma, a quote
// and a new line
const awkwardTexts = "Roadmap, \"2026\"\nsecond line"

// storeAwkwardTask stores a project and a tagged task whose texts have commas,
// quotes and new lines, and returns what the database holds of them
func storeAwkwardTask(t *testing.T, vy *VeriYonetici) (*Proje, *Gorev) {
	t.Helper()

	ctx := context.Background()
	project := &Proje{ID: "awkward-project", Name: awkwardTexts}
	require.NoError(t, vy.ProjeKaydet(ctx, project))

	tags, err := vy.EtiketleriGetirVeyaOlustur(ctx, []string{`say "hi"`, "a,b", "c"})
	require.NoError(t, err)

	created := time.Now()
	task := &Gorev{
		ID: "awkward-task", Title: `Fix "quotes", and commas`, Description: awkwardTexts,
		Status: constants.TaskStatusPending, Priority: constants.PriorityMedium,
		ProjeID: project.ID, CreatedAt: created, UpdatedAt: created,
	}
	require.NoError(t, vy.GorevKaydet(ctx, task))
	require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, task.ID, tags))

	stored, err := vy.GorevGetir(ctx, task.ID)
	require.NoError(t, err)

	return project, stored
}

func TestExportToCSVKeepsWhatACsvReaderReads(t *testing.T) {
	_ = i18n.Initialize(constants.DefaultTestLanguage)
	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)
	project, task := storeAwkwardTask(t, vy)

	data, err := iy.ExportData(ctx, DefaultExportOptions(""))
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "export.csv")
	require.NoError(t, iy.SaveExportToFile(ctx, data, ExportOptions{Format: "csv", OutputPath: path}))

	// Every column comes back as it was stored, whatever it holds
	file, err := os.Open(path)
	require.NoError(t, err)
	rows, err := csv.NewReader(file).ReadAll()
	require.NoError(t, file.Close())
	require.NoError(t, err)

	require.Len(t, rows, 2)
	assert.Equal(t, csvColumns, rows[0])
	assert.Equal(t, []string{
		task.ID, task.Title, task.Description, task.Status, task.Priority, project.Name,
		task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339),
		`a,b;c;say "hi"`,
	}, rows[1])

	// A new file is readable by its owner only
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, fs.FileMode(0o600), info.Mode().Perm())
}

func TestASaveThatFailsLeavesTheFileThatWasThere(t *testing.T) {
	_ = i18n.Initialize(constants.DefaultTestLanguage)
	ctx := context.Background()
	iy := YeniIsYonetici(openFileVeriYonetici(t))

	dir := t.TempDir()
	path := filepath.Join(dir, "export.json")
	require.NoError(t, os.WriteFile(path, []byte("the export of yesterday"), 0o644))

	err := iy.saveExportFile(ctx, path, func(io.Writer) error { return errors.New("the writer gave up") })
	require.ErrorContains(t, err, "the writer gave up")

	// What was at the path is still there, and the staged file is gone
	written, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "the export of yesterday", string(written))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "only the file that was there is left")
}
