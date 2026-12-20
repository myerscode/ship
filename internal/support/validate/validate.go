package validate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/myerscode/ship/internal/git"
)

// GitDirectory validates that the given path is an existing directory
// containing a git repository. It returns the cleaned absolute path
// or an error describing what's wrong.
func GitDirectory(path string) (string, error) {
	// Clean and resolve the path
	cleaned := filepath.Clean(path)

	info, err := os.Stat(cleaned)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("directory does not exist: %s", cleaned)
		}
		return "", fmt.Errorf("cannot access directory: %w", err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf("path is not a directory: %s", cleaned)
	}

	// Verify it's a git repository
	if _, err := git.Run("-C", cleaned, "rev-parse", "--git-dir"); err != nil {
		return "", fmt.Errorf("not a git repository: %s", cleaned)
	}

	return cleaned, nil
}

// DiffRange parses a "from..to" version range string.
// Returns an error with a user-friendly message if the format is invalid.
func DiffRange(diff string) (from, to string, err error) {
	parts := strings.SplitN(diff, "..", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid diff range %q: expected format 'from..to' (e.g. '1.0.0..2.0.0')", diff)
	}
	// Reject a leading dot (from "1.0.0...2.0.0" → to=".2.0.0") and a second separator ("a..b..c").
	if strings.HasPrefix(parts[1], ".") || strings.Contains(parts[1], "..") {
		return "", "", fmt.Errorf("invalid diff range %q: expected format 'from..to' (e.g. '1.0.0..2.0.0')", diff)
	}
	return parts[0], parts[1], nil
}

// OutputPath resolves a user-supplied output file against the repository
// directory. Relative paths are joined to dir; absolute paths are accepted only
// inside dir. It returns the absolute path to read/write and the same path
// relative to dir (what git expects). Paths escaping dir are rejected, so call
// it before anything is written or staged.
func OutputPath(dir, output string) (abs, rel string, err error) {
	return ContainedPath(dir, output, "output path")
}

// ContainedPath resolves p against dir like OutputPath and rejects anything that is not a
// file inside dir (symlinks resolved). what names the path in errors, e.g. "template path".
func ContainedPath(dir, p, what string) (abs, rel string, err error) {
	if p == "" {
		return "", "", fmt.Errorf("%s is empty", what)
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return "", "", fmt.Errorf("cannot resolve directory %s: %w", dir, err)
	}
	target := p
	if !filepath.IsAbs(target) {
		target = filepath.Join(base, target)
	}
	target = filepath.Clean(target)

	// Compare symlink-resolved forms so /var vs /private/var style aliases and links out of the repo are handled.
	r, err := filepath.Rel(resolveExisting(base), resolveExisting(target))
	if err != nil || r == "." || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("%s %q must be a file inside the repository directory %q", what, p, base)
	}
	return filepath.Join(base, r), r, nil
}

// resolveExisting resolves symlinks in the longest existing prefix of p.
func resolveExisting(p string) string {
	var tail []string
	for cur := p; ; {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			for i := len(tail) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, tail[i])
			}
			return resolved
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}
