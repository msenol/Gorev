// Package atomicfile writes a file so that its readers see it whole or not at all
package atomicfile

import (
	"errors"
	"os"
	"path/filepath"
)

// tempPattern is the name pattern of the temporary file: next to the file, hidden,
// named after it
const tempPattern = ".*-*.tmp"

// CreateExclusive makes the file at path with data in it and the mode perm. The
// directory of the path is there already. A file which is there already is left as
// it is: the call then answers an error which wraps os.ErrExist, so that of two
// processes which make a file at once only one succeeds.
//
// The file appears whole or not at all, and its data is on the disk when the call
// answers. The data is written to a temporary file next to the path, then a hard
// link makes it appear at the path. On a file system without hard links the file
// is made at its path and written there, as any other file
func CreateExclusive(path string, data []byte, perm os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(path), tempPattern)
	if err != nil {
		return err
	}
	if err := put(temp, data, perm); err != nil {
		_ = os.Remove(temp.Name())
		return err
	}

	linkErr := link(temp.Name(), path)
	if err := os.Remove(temp.Name()); err != nil && linkErr == nil {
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
