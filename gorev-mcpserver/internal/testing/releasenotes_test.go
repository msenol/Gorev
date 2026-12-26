package testing

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNewestReleaseNumber: the version comes without the v of the headings of
// the changelog, and with nothing else
func TestNewestReleaseNumber(t *testing.T) {
	require.Regexp(t, `^\d+\.\d+\.\d+$`, NewestReleaseNumber(t, filepath.Join("..", "..", "..")))
}
