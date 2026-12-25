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

// "mcp-publisher validate", which every release runs, is the authority on what the
// registry takes. This test needs no network, and reads the one rule the registry
// refused at the publication of v0.18.1: the schema of the registry (2025-12-11/
// server.schema.json, which server.json names) limits the description to 100
// characters. The entry had grown to 175 with the pages of v0.18.0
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
