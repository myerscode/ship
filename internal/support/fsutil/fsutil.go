package fsutil

import "os"

// DefaultFilePermissions is the standard permission mode for files written by Ship.
// 0640 = owner read/write, group read, others no access.
const DefaultFilePermissions = os.FileMode(0640)

// Exists reports whether the named file or directory exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// WriteFile writes data to a file using Ship's default secure permissions.
func WriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, DefaultFilePermissions)
}
