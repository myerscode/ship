package changelog

import (
	"os"
)

// FileExists checks if a file exists
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// WriteChangelog writes changelog entries to a file
func WriteChangelog(path string, entries []ChangelogEntry) error {
	content := FormatMarkdown(entries)
	return os.WriteFile(path, []byte(content), 0644)
}
