package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// replaceFile writes data over the file at path, which holds old. It writes
// in place, so a link, the file's permissions and its owner stay as they are.
// A copy of the old bytes sits beside the file while it is written; it is
// removed unless a failed write could not be undone.
func replaceFile(path string, old, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return writeError(err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return writeError(err)
	}
	file.Close()

	backup, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".pcm-fmt-backup-")
	if err != nil {
		return writeError(err)
	}
	_, err = backup.Write(old)
	if closeErr := backup.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(backup.Name())
		return writeError(err)
	}

	if err := os.WriteFile(path, data, info.Mode().Perm()); err != nil {
		if os.WriteFile(path, old, info.Mode().Perm()) != nil {
			return fmt.Errorf("Cannot write file: %v. Its old content is in %s.", err, backup.Name())
		}
		os.Remove(backup.Name())
		return writeError(err)
	}
	os.Remove(backup.Name())
	return nil
}

func writeError(err error) error {
	if pathError, ok := err.(*os.PathError); ok {
		err = pathError.Err
	}
	return fmt.Errorf("Cannot write file: %v.", err)
}
