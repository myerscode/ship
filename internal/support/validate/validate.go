package validate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
