package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// executableMagics are the first bytes of the executables the releases ship: ELF
// on Linux, Mach-O on macOS and PE on Windows
var executableMagics = []string{
	"\x7fELF",
	"\xcf\xfa\xed\xfe", "\xce\xfa\xed\xfe", "\xfe\xed\xfa\xcf", "\xfe\xed\xfa\xce",
	"MZ",
}

// TestTheRepositoryTracksNoExecutable pins the rule of CLAUDE.md which keeps
// binaries out of the repository. An ELF binary of v0.15.5 which a build wrote
// under gorev-mcpserver/binaries was tracked for fifteen months: 17 MB in every
// clone, which nothing referred to
func TestTheRepositoryTracksNoExecutable(t *testing.T) {
	for _, path := range trackedFiles(t) {
		head := headOf(t, path)
		for _, magic := range executableMagics {
			if bytes.HasPrefix(head, []byte(magic)) {
				t.Errorf("%s is an executable: a build writes it, the repository tracks its sources", path)
			}
		}
	}
}

// headOf gives the first bytes of a file. One which is no regular file, a link
// or a directory of a submodule, has none here
func headOf(t *testing.T, path string) []byte {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() {
		_ = file.Close()
	}()
	head := make([]byte, 4)
	read, _ := file.Read(head)
	return head[:read]
}

// trackedFiles gives the files git tracks in the repository, by their paths. A
// copy of the module which is no repository has none: a test which needs them is
// skipped there
func trackedFiles(t *testing.T) []string {
	t.Helper()

	output, err := exec.Command("git", "-C", repositoryRoot, "ls-files", "-z").Output()
	if err != nil {
		t.Skipf("the repository is not checked out with git: %v", err)
	}
	var paths []string
	for _, path := range strings.Split(string(output), "\x00") {
		if path != "" {
			paths = append(paths, filepath.Join(repositoryRoot, path))
		}
	}
	require.NotEmpty(t, paths, "git tracks the files of the repository")
	return paths
}
