// Package atomicfile writes a file so that its readers see it whole or not at all
package atomicfile

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// Staged is a new file on its way to Path: it is written under a temporary name
// next to Path and gets its name with Commit. A reader of Path sees either what was
// there or the whole new file, never half of it, and a failed write leaves what was
// there. The new file is readable by its owner only
type Staged struct {
	*os.File
	path string
}

// Stage creates the staged file for path. The directory of path has to exist
func Stage(path string) (*Staged, error) {
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return nil, err
	}
	return &Staged{File: file, path: path}, nil
}

// Finish closes the file and reports the error of the writing, or the error of the
// close when the writing succeeded: what was written is complete only when the close
// succeeds
func (s *Staged) Finish(writeErr error) error {
	if closeErr := s.Close(); writeErr == nil {
		return closeErr
	}
	return writeErr
}

// Discard removes the staged file and says so when it cannot: the file stays behind
// under its temporary name, which nothing else uses
func (s *Staged) Discard() {
	if err := os.Remove(s.Name()); err != nil {
		slog.Warn("could not remove a staged file", "path", s.Name(), "error", err)
	}
}

// Commit gives the staged file its path in place of what was there. A file that
// could not be committed is removed
func (s *Staged) Commit() error {
	if err := os.Rename(s.Name(), s.path); err != nil {
		s.Discard()
		return err
	}
	return nil
}

// CreateExclusive makes the file at path with data in it and the mode perm. The
// directory of the path is there already. A file which is there already is left as
// it is: the call then answers an error which wraps os.ErrExist, so that of two
// processes which make a file at once only one succeeds.
//
// The file appears whole or not at all, and its data is on the disk when the call
// answers. The data is written to a staged file next to the path, then a hard link
// makes it appear at the path. On a file system without hard links the file is made
// at its path and written there, as any other file
func CreateExclusive(path string, data []byte, perm os.FileMode) error {
	// A file which is there is left as it is: nothing is written for it. Two
	// processes which see no file at once are told apart by the link
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s: %w", path, os.ErrExist)
	}

	staged, err := Stage(path)
	if err != nil {
		return err
	}
	if err := put(staged.File, data, perm); err != nil {
		staged.Discard()
		return err
	}

	linkErr := link(staged.Name(), path)
	if err := os.Remove(staged.Name()); err != nil && linkErr == nil {
		return err
	}
	switch {
	case errors.Is(linkErr, os.ErrExist):
		return linkErr
	case linkErr != nil:
		// No hard links on this file system. When the file cannot be made there
		// either, the error names both
		if err := createInPlace(path, data, perm); err != nil {
			return errors.Join(linkErr, err)
		}
	}
	return nil
}

// link makes a second name for a file. It stands for os.Link, and a test replaces
// it to play a file system without hard links
var link = os.Link

// createInPlace makes the file at its path and writes the data into it: the way
// of a file system without hard links
func createInPlace(path string, data []byte, perm os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	return put(file, data, perm)
}

// put writes the data to the open file, with the mode perm, on the disk, and
// closes the file. The mode is set after the file is made, so that the file has
// exactly the mode given, whatever the process allows for new files
func put(file *os.File, data []byte, perm os.FileMode) error {
	_, err := file.Write(data)
	if chmodErr := file.Chmod(perm); err == nil {
		err = chmodErr
	}
	if syncErr := file.Sync(); err == nil {
		err = syncErr
	}
	return errors.Join(err, file.Close())
}
