package git

import (
	"os"
	"os/exec"
	"strings"
	"time"
)

type tagDate struct {
	name string
	date time.Time
}

// forEachTagRef lists "<tag name>\t<creator date>" for the refs under pattern.
// creatordate is the tagger date for an annotated tag and the commit date for a lightweight one.
func forEachTagRef(path, pattern string) (string, error) {
	cmd := exec.Command("git", "-C", path, "for-each-ref", "--format=%(refname:strip=2)%09%(creatordate:iso-strict)", pattern)
	cmd.Env = cleanGitEnv(os.Environ())
	out, err := cmd.Output()
	return string(out), err
}

// parseTagDates parses forEachTagRef output, skipping lines whose date does not parse.
func parseTagDates(out string) []tagDate {
	var res []tagDate
	for _, l := range strings.Split(out, "\n") {
		name, date, ok := strings.Cut(strings.TrimSpace(l), "\t")
		if !ok {
			continue
		}
		t, err := time.Parse(time.RFC3339, date)
		if err != nil {
			continue
		}
		res = append(res, tagDate{name: name, date: t})
	}
	return res
}

// cleanGitEnv drops variables that would redirect git away from the -C path
// (for example when ship itself runs inside a git hook).
func cleanGitEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_NAMESPACE", "GIT_PREFIX":
			continue
		}
		out = append(out, kv)
	}
	return out
}
