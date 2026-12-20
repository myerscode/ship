package fsutil

import (
	"os"
	"path/filepath"
)

// DefaultFilePermissions is the standard permission mode for files written by Ship.
// 0640 = owner read/write, group read, others no access.
const DefaultFilePermissions = os.FileMode(0640)

// Exists reports whether the named file or directory exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// WriteFile atomically replaces path with data: it writes a temp file in the same
// directory and renames it over the target, so a failure never leaves a truncated file.
// An existing file keeps its mode (and a symlink is written through); a new one gets
// DefaultFilePermissions.
func WriteFile(path string, data []byte) error {
	mode := DefaultFilePermissions
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after a successful rename

	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), mode)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
