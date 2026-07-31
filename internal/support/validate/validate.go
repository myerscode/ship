package validate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	cmd := exec.Command("git", "-C", cleaned, "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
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
	// Reject results that start with a dot (e.g. from "1.0.0...2.0.0" → to=".2.0.0")
	if strings.HasPrefix(parts[1], ".") {
		return "", "", fmt.Errorf("invalid diff range %q: expected format 'from..to' (e.g. '1.0.0..2.0.0')", diff)
	}
	return parts[0], parts[1], nil
}
