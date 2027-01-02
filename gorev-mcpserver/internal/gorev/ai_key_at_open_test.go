package gorev

import (
	"bytes"
	"context"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/secret"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordOfAnOlderServer writes the configuration of a provider for a project as
// an older version of the server did: with the key in clear
func recordOfAnOlderServer(t *testing.T, vy *VeriYonetici, projectID, key string) {
	t.Helper()
	now := time.Now()
	_, err := vy.db.Exec("INSERT INTO ai_providers (id, project_id, provider, api_key_encrypted, model, temperature, max_tokens, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		"older-"+projectID, projectID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000, now, now)
	require.NoError(t, err)
}

// databaseOfAnOlderServer makes a database with every migration in which an older
// version of the server configured a provider for each project named, with its key
// in clear, and is closed. It gives the path of the database and the IDs of the
// projects. The key which seals is named for the rest of the test: there is none yet
func databaseOfAnOlderServer(t *testing.T, key string, projects ...string) (string, []string) {
	t.Helper()
	nameAKeyFile(t)
	path := filepath.Join(t.TempDir(), "gorev.db")
	vy, err := YeniVeriYoneticiWithMigrationsFS(path, veri.MigrationsFS())
	require.NoError(t, err)

	ids := make([]string, 0, len(projects))
	for _, name := range projects {
		project, err := vy.ProjeOlustur(context.Background(), name, "")
		require.NoError(t, err)
		recordOfAnOlderServer(t, vy, project.ID, key)
		ids = append(ids, project.ID)
	}
	require.NoError(t, vy.Kapat())
	return path, ids
}

// TestAKeyInClearIsSealedWhenTheDatabaseIsOpened pins that every record which an
// older version of the server wrote, with the key in clear, is sealed when the
// database is opened: nothing of the server reads a key in clear. The records
// were left as they were until each was first read
func TestAKeyInClearIsSealedWhenTheDatabaseIsOpened(t *testing.T) {
	const key = "sk-or-v1-older0123456789"
	path, projects := databaseOfAnOlderServer(t, key, "First", "Second")

	vy := openVeriYoneticiAt(t, path)
	for _, project := range projects {
		stored := storedAIKey(t, vy, project)
		assert.True(t, secret.Sealed(stored), "the key of the project %s is sealed before anything reads it", project)

		config, err := vy.AISAProviderGetir(context.Background(), project)
		require.NoError(t, err)
		require.NotNil(t, config)
		opened, err := config.OpenedAPIKey()
		require.NoError(t, err)
		assert.Equal(t, key, opened, "the key comes back as it was written")
	}
}

// TestAKeyWhichCannotBeSealedIsSaidOnce pins what is said of a record which holds
// its key in clear and cannot be sealed: the record keeps it and gives it all the
// same, and the log names the record once, not at every read
func TestAKeyWhichCannotBeSealedIsSaidOnce(t *testing.T) {
	const key = "sk-or-v1-older0123456789"
	path, projects := databaseOfAnOlderServer(t, key, "AI")
	project := projects[0]

	// No key which seals can be made from here on
	blockSealing(t)

	var lines bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&lines)
	t.Cleanup(func() { log.SetOutput(previous) })
	said := func() int { return strings.Count(lines.String(), project) }

	vy := openVeriYoneticiAt(t, path)
	require.Equal(t, 1, said(), "the record is named once, when the database is opened")

	for read := 1; read <= 2; read++ {
		config, err := vy.AISAProviderGetir(context.Background(), project)
		require.NoError(t, err)
		require.NotNil(t, config)
		opened, err := config.OpenedAPIKey()
		require.NoError(t, err)
		assert.Equal(t, key, opened, "the key is given in clear all the same")
		assert.Equal(t, 1, said(), "the %d. read does not say it again", read)
	}
	assert.False(t, secret.Sealed(storedAIKey(t, vy, project)), "the record keeps its key in clear")
}
