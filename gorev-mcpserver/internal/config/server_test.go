package config

import (
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cleanGlobal removes any global configuration a test installed, so the
// package tests cannot leak state into one another
func cleanGlobal(t *testing.T) {
	t.Helper()
	SetGlobalConfig(nil)
	t.Cleanup(func() { SetGlobalConfig(nil) })
}

func TestDefaultConfigWithoutEnvironment(t *testing.T) {
	t.Setenv("GOREV_MODE", "")
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_API_PORT", "")

	cfg := DefaultConfig()

	assert.Equal(t, ModeLocal, cfg.Mode)
	assert.Equal(t, "", cfg.CentralizedDBPath)
	assert.Equal(t, constants.DefaultAPIPort, cfg.Port)
	assert.True(t, cfg.AllowLocalPaths)
}

func TestDefaultConfigCentralizedMode(t *testing.T) {
	t.Setenv("GOREV_MODE", "centralized")
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_API_PORT", "")

	cfg := DefaultConfig()

	assert.Equal(t, ModeCentralized, cfg.Mode)
	assert.Equal(t, "/data/gorev.db", cfg.CentralizedDBPath)
	assert.False(t, cfg.AllowLocalPaths)
}

func TestDefaultConfigEnvironmentOverrides(t *testing.T) {
	t.Setenv("GOREV_MODE", "centralized")
	t.Setenv("GOREV_DB_PATH", "/srv/gorev/gorev.db")
	t.Setenv("GOREV_API_PORT", "9999")

	cfg := DefaultConfig()

	assert.Equal(t, ModeCentralized, cfg.Mode)
	assert.Equal(t, "/srv/gorev/gorev.db", cfg.CentralizedDBPath)
	assert.Equal(t, "9999", cfg.Port)
	assert.False(t, cfg.AllowLocalPaths)
}

func TestDefaultConfigUnknownMode(t *testing.T) {
	t.Setenv("GOREV_MODE", "bogus")
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_API_PORT", "")

	cfg := DefaultConfig()

	assert.Equal(t, ServerMode("bogus"), cfg.Mode)
	assert.Equal(t, "", cfg.CentralizedDBPath)
	assert.False(t, cfg.AllowLocalPaths)
}

func TestGlobalConfigRoundTrip(t *testing.T) {
	cleanGlobal(t)

	custom := &ServerConfig{Mode: ModeCentralized, CentralizedDBPath: "/tmp/x.db", Port: "5082"}
	SetGlobalConfig(custom)

	require.Same(t, custom, GetGlobalConfig())
	assert.True(t, IsCentralizedMode())
	assert.False(t, IsLocalMode())
}

func TestGlobalConfigDefaultsWhenUnset(t *testing.T) {
	cleanGlobal(t)
	t.Setenv("GOREV_MODE", "local")
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_API_PORT", "")

	cfg := GetGlobalConfig()

	assert.Equal(t, ModeLocal, cfg.Mode)
	assert.True(t, IsLocalMode())
	assert.False(t, IsCentralizedMode())
}
