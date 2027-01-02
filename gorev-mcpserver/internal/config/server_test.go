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

// setEnv sets the three configuration variables, empty unless overridden
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{"GOREV_MODE", "GOREV_DB_PATH", "GOREV_API_PORT"} {
		t.Setenv(key, env[key])
	}
}

func TestDefaultConfig(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want *ServerConfig
	}{
		{"local by default", nil, &ServerConfig{
			Mode: ModeLocal, Port: constants.DefaultAPIPort, AllowLocalPaths: true,
		}},
		{"centralized gets the docker path", map[string]string{"GOREV_MODE": "centralized"}, &ServerConfig{
			Mode: ModeCentralized, CentralizedDBPath: "/data/gorev.db", Port: constants.DefaultAPIPort,
		}},
		{"the environment wins", map[string]string{
			"GOREV_MODE": "centralized", "GOREV_DB_PATH": "/srv/gorev/gorev.db", "GOREV_API_PORT": "9999",
		}, &ServerConfig{
			Mode: ModeCentralized, CentralizedDBPath: "/srv/gorev/gorev.db", Port: "9999",
		}},
		{"an unknown mode is neither", map[string]string{"GOREV_MODE": "bogus"}, &ServerConfig{
			Mode: ServerMode("bogus"), Port: constants.DefaultAPIPort,
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, tc.env)
			assert.Equal(t, tc.want, DefaultConfig())
		})
	}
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
	setEnv(t, nil)

	cfg := GetGlobalConfig()

	assert.Equal(t, ModeLocal, cfg.Mode)
	assert.True(t, IsLocalMode())
	assert.False(t, IsCentralizedMode())
}
