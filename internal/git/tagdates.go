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

// forEachTagRef lists "<tag name>\t<creator date>\t<target commit date>" for the refs under pattern.
// creatordate is the tagger date for an annotated tag and the commit date for a lightweight one.
// An annotated tag without a tagger line (legacy or imported) has no creator date, so the
// date of the commit it points at is listed too.
func forEachTagRef(path, pattern string) (string, error) {
	cmd := exec.Command("git", "-C", path, "for-each-ref", "--format=%(refname:strip=2)%09%(creatordate:iso-strict)%09%(*committerdate:iso-strict)", pattern)
	cmd.Env = cleanGitEnv(os.Environ())
	out, err := cmd.Output()
	return string(out), err
}

// parseTagDates parses forEachTagRef output, skipping lines with no usable date.
// Dates are returned in the local time zone so entries read the same as an upcoming one.
func parseTagDates(out string) []tagDate {
	var res []tagDate
	for _, l := range strings.Split(out, "\n") {
		fields := strings.Split(strings.TrimSpace(l), "\t")
		if len(fields) < 2 {
			continue
		}
		name := fields[0]
		t, err := time.Parse(time.RFC3339, fields[1])
		if err != nil && len(fields) > 2 {
			t, err = time.Parse(time.RFC3339, fields[2])
		}
		if err != nil {
			continue
		}
		res = append(res, tagDate{name: name, date: t.In(time.Local)})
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
