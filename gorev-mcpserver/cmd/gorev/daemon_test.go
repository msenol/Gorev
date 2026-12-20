package main

import (
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDetachedDaemonArgsPassesTheLanguage pins that the daemon this process forks
// inherits the language the process resolved, as a --lang flag of its own
func TestDetachedDaemonArgsPassesTheLanguage(t *testing.T) {
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	assert.Equal(t, []string{"daemon", "--port", "5082", "--lang", "en"}, detachedDaemonArgs("5082", "", ""))
	assert.Equal(t,
		[]string{"daemon", "--port", "5090", "--mode", "centralized", "--db-path", "/tmp/gorev.db", "--lang", "en"},
		detachedDaemonArgs("5090", "centralized", "/tmp/gorev.db"))
}
