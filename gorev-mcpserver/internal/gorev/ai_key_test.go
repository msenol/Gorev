package gorev

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/secret"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nameAKeyFile sends the key which seals to a directory of the test, where there
// is none yet: not under the home directory of the user who runs the tests. The
// helpers of the package testing cannot be used here, that package imports this one
func nameAKeyFile(t *testing.T) {
	t.Helper()
	t.Setenv(secret.EnvKeyFile, filepath.Join(t.TempDir(), "ai.key"))
}

// aiKeyDatabase opens a database of its own, with every migration. The key which
// seals the keys of the providers is named for the rest of the test
func aiKeyDatabase(t *testing.T) *VeriYonetici {
	t.Helper()
	nameAKeyFile(t)
	vy, err := YeniVeriYonetici(filepath.Join(t.TempDir(), "gorev.db"), "file://../../internal/veri/migrations")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, vy.Kapat()) })
	return vy
}

// storedAIKey gives the key of the provider of a project as the database holds it
func storedAIKey(t *testing.T, vy *VeriYonetici, projectID string) string {
	t.Helper()
	var stored string
	require.NoError(t, vy.db.QueryRow("SELECT api_key_encrypted FROM ai_providers WHERE project_id = ?", projectID).Scan(&stored))
	return stored
}

// blockSealing leaves no way to make the key which seals, for the rest of the
// test: the key file is named under a path which is a file already
func blockSealing(t *testing.T) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	require.NoError(t, os.WriteFile(blocker, []byte("a file, not the directory of the key"), 0600))
	t.Setenv(secret.EnvKeyFile, filepath.Join(blocker, "ai.key"))
}

// TestTheKeyOfAnAIProviderIsNotStoredInClear pins that the key of an AI provider
// is not held in clear by the database: the column is named as if it were
// encrypted, and it held the key as the tool was given it. A workspace database
// sits in the folder of a project, where it is copied and committed. The key which
// seals is a file under the home directory of the user, and the key comes back
// from the database to the process which needs it
func TestTheKeyOfAnAIProviderIsNotStoredInClear(t *testing.T) {
	ctx := context.Background()
	vy := aiKeyDatabase(t)
	project, err := vy.ProjeOlustur(ctx, "AI", "The project of the provider")
	require.NoError(t, err)
	const key = "sk-or-v1-0123456789abcdef"

	require.NoError(t, vy.AISAProviderKaydet(ctx, project.ID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000))

	stored := storedAIKey(t, vy, project.ID)
	assert.NotContains(t, stored, key, "the database holds the key in clear")
	assert.True(t, secret.Sealed(stored), "the database holds the key sealed: %q", stored)

	// The key which seals is kept in a file which only its owner reads
	sealing := secret.DefaultPath()
	written, err := os.ReadFile(sealing)
	require.NoError(t, err)
	assert.Len(t, written, 32)
	// Nothing is left next to the key: no temporary file of the making
	entries, err := os.ReadDir(filepath.Dir(sealing))
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "ai.key", entries[0].Name())
	if runtime.GOOS != "windows" {
		info, err := os.Stat(sealing)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	}

	config, err := vy.AISAProviderGetir(ctx, project.ID)
	require.NoError(t, err)
	require.NotNil(t, config)
	opened, err := config.OpenedAPIKey()
	require.NoError(t, err)
	assert.Equal(t, key, opened, "the key comes back as it was given")
	assert.Equal(t, "openrouter", config.Provider)
	assert.Equal(t, "openai/gpt-4o-mini", config.Model)

	// The key is saved again: sealed differently, and the same key comes back
	require.NoError(t, vy.AISAProviderKaydet(ctx, project.ID, "openrouter", key, "openai/gpt-4o-mini", 0.2, 1000))
	assert.NotEqual(t, stored, storedAIKey(t, vy, project.ID), "the same key is sealed differently every time")
	config, err = vy.AISAProviderGetir(ctx, project.ID)
	require.NoError(t, err)
	opened, err = config.OpenedAPIKey()
	require.NoError(t, err)
	assert.Equal(t, key, opened)
	assert.InDelta(t, 0.2, config.Temperature, 0.0001)
	assert.Equal(t, 1000, config.MaxTokens)

	// A configuration whose key cannot be sealed is not stored
	other, err := vy.ProjeOlustur(ctx, "No key file", "")
	require.NoError(t, err)
	t.Run("a key which cannot be sealed is not stored", func(t *testing.T) {
		blockSealing(t)

		err := vy.AISAProviderKaydet(ctx, other.ID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000)
		require.Error(t, err)
		assert.Contains(t, err.Error(), secret.DefaultPath(), "the error names the key file")

		config, err := vy.AISAProviderGetir(ctx, other.ID)
		require.NoError(t, err)
		assert.Nil(t, config)
	})
}

// TestAKeyStoredInClearIsSealedWhenItIsFirstRead pins what becomes of a record
// which an older version of the server wrote, with the key in clear: it is sealed
// the first time it is read, and the key is given either way
func TestAKeyStoredInClearIsSealedWhenItIsFirstRead(t *testing.T) {
	ctx := context.Background()
	vy := aiKeyDatabase(t)
	project, err := vy.ProjeOlustur(ctx, "AI", "")
	require.NoError(t, err)
	const key = "sk-or-v1-0123456789abcdef"

	// The record as an older version wrote it
	now := time.Now()
	_, err = vy.db.Exec("INSERT INTO ai_providers (id, project_id, provider, api_key_encrypted, model, temperature, max_tokens, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		"older", project.ID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000, now, now)
	require.NoError(t, err)

	config, err := vy.AISAProviderGetir(ctx, project.ID)
	require.NoError(t, err)
	require.NotNil(t, config)

	opened, err := config.OpenedAPIKey()
	require.NoError(t, err)
	assert.Equal(t, key, opened, "the key is given")
	assert.True(t, secret.Sealed(storedAIKey(t, vy, project.ID)), "the record is sealed now")
	assert.Equal(t, config.UpdatedAt, config.CreatedAt, "the record was not changed by its user")

	// A record which is sealed is left as it is
	sealed := storedAIKey(t, vy, project.ID)
	config, err = vy.AISAProviderGetir(ctx, project.ID)
	require.NoError(t, err)
	opened, err = config.OpenedAPIKey()
	require.NoError(t, err)
	assert.Equal(t, key, opened)
	assert.Equal(t, sealed, storedAIKey(t, vy, project.ID))

	// A record in clear whose key cannot be sealed is given all the same, the key
	// in clear
	_, err = vy.db.Exec("UPDATE ai_providers SET api_key_encrypted = ? WHERE project_id = ?", key, project.ID)
	require.NoError(t, err)
	t.Run("in clear, and no key file can be made", func(t *testing.T) {
		blockSealing(t)

		config, err := vy.AISAProviderGetir(ctx, project.ID)
		require.NoError(t, err)
		require.NotNil(t, config)
		opened, err := config.OpenedAPIKey()
		require.NoError(t, err)
		assert.Equal(t, key, opened)
	})
}

// TestASealedKeyIsOpenedUnderTheHomeWhichSealedIt pins that the database alone is
// worth nothing on another machine, or for another user: without the key file
// which sealed, the record is there and the key is not given. The error names the
// key file
func TestASealedKeyIsOpenedUnderTheHomeWhichSealedIt(t *testing.T) {
	ctx := context.Background()
	vy := aiKeyDatabase(t)
	project, err := vy.ProjeOlustur(ctx, "AI", "")
	require.NoError(t, err)
	const key = "sk-or-v1-0123456789abcdef"
	require.NoError(t, vy.AISAProviderKaydet(ctx, project.ID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000))

	// Another machine, another key file: there is none
	t.Setenv(secret.EnvKeyFile, filepath.Join(t.TempDir(), "ai.key"))
	require.NoFileExists(t, secret.DefaultPath())

	config, err := vy.AISAProviderGetir(ctx, project.ID)
	require.NoError(t, err)
	require.NotNil(t, config, "the record is read")
	assert.Equal(t, "openrouter", config.Provider)

	opened, err := config.OpenedAPIKey()
	require.Error(t, err)
	assert.Empty(t, opened)
	assert.Contains(t, err.Error(), secret.DefaultPath(), "the error names the key file")
}
