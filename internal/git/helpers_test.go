package git

import (
	"testing"

	"github.com/myerscode/ship/internal/version"

	"github.com/purpleclay/gitz/gittest"
)

// messages returns the subject of each commit, in order.
func messages(commits []Commit) []string {
	out := make([]string, len(commits))
	for i, c := range commits {
		out[i] = c.Message
	}
	return out
}

// versionStrings returns each version's string form, in order.
func versionStrings(vs []*version.Version) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.String()
	}
	return out
}

// tagNamesOf returns the tag name of each history entry, in order.
func tagNamesOf(infos []TagInfo) []string {
	out := make([]string, len(infos))
	for i, info := range infos {
		out[i] = info.Tag
	}
	return out
}

// commitFile writes, stages and commits one file in the gittest repository.
func commitFile(t *testing.T, name, message string) {
	t.Helper()
	gittest.WriteFile(t, name, name, 0o644)
	gittest.StageFile(t, name)
	gittest.Commit(t, message)
}
