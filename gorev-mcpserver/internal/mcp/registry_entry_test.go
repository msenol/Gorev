package mcp

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// registryEntry is the manifest of the server for the MCP Registry, by its path
// in the repository
const registryEntry = "server.json"

// The publisher of the registry decides what the registry takes: a pull request which
// changes the entry runs "mcp-publisher validate", and so does every release before it
// publishes. This test reads, where there is no network, the one rule the registry
// refused at the publication of v0.18.1: the schema of the registry (2025-12-11/
// server.schema.json, which server.json names) limits the description of a server to
// 100 characters, and the entry had grown to 175 with the pages of v0.18.0
func TestTheRegistryEntryFitsTheLimitOfTheRegistry(t *testing.T) {
	var entry struct {
		Description string `json:"description"`
	}
	require.NoError(t, json.Unmarshal(repositoryFile(t, registryEntry), &entry))

	characters := utf8.RuneCountInString(entry.Description)
	require.LessOrEqual(t, characters, 100,
		"%s describes the server in %d characters, and the registry takes 100 at most: %s",
		registryEntry, characters, entry.Description)
}
