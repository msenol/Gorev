package gorev

import (
	"log/slog"
	"os"
	"path/filepath"
)

// stagedFile is a new file on its way to path: it is written under a temporary name
// next to path and gets its name with commit. A reader of path sees either what was
// there or the whole new file, never half of it, and a failed write leaves what was
// there. The new file is readable by its owner only.
type stagedFile struct {
	*os.File
	path string
}

// stageFile creates the staged file for path. The directory of path has to exist.
func stageFile(path string) (*stagedFile, error) {
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return nil, err
	}
	return &stagedFile{File: file, path: path}, nil
}

// close closes the file and reports the error of the writing, or the error of the
// close when the writing succeeded: what was written is complete only when the close
// succeeds.
func (sf *stagedFile) close(writeErr error) error {
	if cerr := sf.Close(); writeErr == nil {
		return cerr
	}
	return writeErr
}

// discard removes the staged file and says so when it cannot: the file stays behind
// under its temporary name, which nothing else uses.
func (sf *stagedFile) discard() {
	if err := os.Remove(sf.Name()); err != nil {
		slog.Warn("could not remove a staged file", "path", sf.Name(), "error", err)
	}
}

// commit gives the staged file its path. A file that could not be committed is removed.
func (sf *stagedFile) commit() error {
	if err := os.Rename(sf.Name(), sf.path); err != nil {
		sf.discard()
		return err
	}
	return nil
}
