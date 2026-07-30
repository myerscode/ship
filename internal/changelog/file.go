package changelog

import (
	"ship/internal/support/fsutil"
)

// WriteChangelog writes changelog entries to a file
func WriteChangelog(path string, entries []ChangelogEntry) error {
	content := FormatMarkdown(entries)
	return fsutil.WriteFile(path, []byte(content))
}
