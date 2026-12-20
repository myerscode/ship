package git

import (
	"fmt"
	"os"
	"path/filepath"
)

// RestoreFile undoes a write plus stage of filename (relative to the repository path):
// a file tracked in HEAD returns to its committed content, a file HEAD does not have is
// unstaged and deleted. Only commands from git 2.15 are used (checkout HEAD resets index and worktree). It is meant for a clean tree, where HEAD is the pre-change state.
func (s *Service) RestoreFile(filename string) error {
	if _, err := runGit(gitCmd("-C", s.config.Path, "cat-file", "-e", "HEAD:./"+filepath.ToSlash(filename))); err == nil {
		if _, err := runGit(gitCmd("-C", s.config.Path, "checkout", "HEAD", "--", filename)); err != nil {
			return fmt.Errorf("failed to restore %s: %w", filename, err)
		}
		return nil
	}
	if _, err := runGit(gitCmd("-C", s.config.Path, "rm", "--cached", "--force", "--ignore-unmatch", "-q", "--", filename)); err != nil {
		return fmt.Errorf("failed to unstage %s: %w", filename, err)
	}
	path := filename
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.config.Path, filename)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove %s: %w", filename, err)
	}
	return nil
}
