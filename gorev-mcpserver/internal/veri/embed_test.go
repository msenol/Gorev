package veri

import (
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The migration runner applies the up files in the order of their version numbers and
// skips the versions it recorded before. A gap in the numbers or an up file without a
// down file would leave a database at a version the runner never reaches or cannot leave.
func TestMigrationsFS(t *testing.T) {
	migrations, err := MigrationsFS()
	require.NoError(t, err)

	entries, err := fs.ReadDir(migrations, ".")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	const up, down = 1, 2
	found := map[int]int{}
	for _, entry := range entries {
		name := entry.Name()
		require.False(t, entry.IsDir(), "%s is a directory", name)

		number := strings.SplitN(name, "_", 2)[0]
		version, err := strconv.Atoi(number)
		require.NoError(t, err, "%s does not start with a version number", name)
		require.Len(t, number, 6, "%s does not start with a six digit version", name)

		switch {
		case strings.HasSuffix(name, ".up.sql"):
			found[version] |= up
		case strings.HasSuffix(name, ".down.sql"):
			found[version] |= down
		default:
			t.Fatalf("%s is neither an up nor a down migration", name)
		}

		content, err := fs.ReadFile(migrations, name)
		require.NoError(t, err)
		require.NotEmpty(t, content, "%s is empty", name)
	}

	versions := make([]int, 0, len(found))
	for version := range found {
		versions = append(versions, version)
	}
	sort.Ints(versions)

	for index, version := range versions {
		require.Equal(t, index+1, version, "the versions have to run from 1 without a gap")
		require.Equal(t, up|down, found[version], "version %d needs an up and a down migration", version)
	}
}
