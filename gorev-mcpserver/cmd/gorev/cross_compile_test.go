package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTheModuleAndItsTestsBuildForWindows pins that the module and its tests
// compile for Windows, one of the systems the binary is released for. The tests
// of this package did not: one sent a signal with syscall.Kill, which exists on
// Unix alone, so no test of the package could run there. What compiles the tests
// is the vet of the module for that system. It needs the go tool: where there is
// none, it is skipped
func TestTheModuleAndItsTestsBuildForWindows(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not installed")
	}

	root, err := filepath.Abs(moduleRoot)
	require.NoError(t, err)

	// The Windows binary is built without cgo too (build-all of the Makefile)
	vet := exec.Command(goTool, "vet", "./...")
	vet.Dir = root
	vet.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	out, err := vet.CombinedOutput()
	require.NoError(t, err, "the module or its tests do not compile for Windows:\n%s", out)
}
