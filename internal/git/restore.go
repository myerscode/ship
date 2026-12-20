package git

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// FileSnapshot records a file's state (existence, bytes, mode and whether the index tracks it)
// before ship writes it, so a failed release can put back exactly what the user had.
type FileSnapshot struct {
	svc     *Service
	name    string // as given, relative to the repository path unless absolute
	path    string // absolute or cwd-resolved location on disk
	existed bool
	data    []byte
	mode    os.FileMode
	indexed bool // the index had an entry for the file
}

// SnapshotFile captures filename (relative to the repository path) for a later Restore.
func (s *Service) SnapshotFile(filename string) (*FileSnapshot, error) {
	path := filename
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.config.Path, filename)
	}
	snap := &FileSnapshot{svc: s, name: filename, path: path}
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("failed to inspect %s: %w", filename, err)
	default:
		if snap.data, err = os.ReadFile(path); err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", filename, err)
		}
		snap.existed, snap.mode = true, info.Mode().Perm()
	}
	out, err := runGit(gitCmd("-C", s.config.Path, "ls-files", "--", filename))
	if err != nil {
		return nil, fmt.Errorf("failed to inspect the index for %s: %w", filename, err)
	}
	snap.indexed = len(out) > 0
	return snap, nil
}

// Restore puts the file and its index entry back as they were at snapshot time: a file that
// existed gets its bytes and mode back (tracked, ignored or untracked alike), a file that did
// not exist is deleted. Only commands from git 2.15 are used.
func (f *FileSnapshot) Restore() error {
	s := f.svc
	if f.indexed {
		// The tree was clean, so the pre-write index entry equals HEAD.
		if _, err := runGit(gitCmd("-C", s.config.Path, "reset", "-q", "HEAD", "--", f.name)); err != nil {
			return fmt.Errorf("failed to unstage %s: %w", f.name, err)
		}
	} else if _, err := runGit(gitCmd("-C", s.config.Path, "rm", "--cached", "--force", "--ignore-unmatch", "-q", "--", f.name)); err != nil {
		return fmt.Errorf("failed to unstage %s: %w", f.name, err)
	}
	if !f.existed {
		if err := os.Remove(f.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to remove %s: %w", f.name, err)
		}
		return nil
	}
	if err := os.WriteFile(f.path, f.data, f.mode); err != nil {
		return fmt.Errorf("failed to restore %s: %w", f.name, err)
	}
	if err := os.Chmod(f.path, f.mode); err != nil {
		return fmt.Errorf("failed to restore the mode of %s: %w", f.name, err)
	}
	return nil
}

// IsIgnored reports whether git ignores filename (relative to the repository path), in which
// case `git add` refuses it. A tracked file is never ignored.
func (s *Service) IsIgnored(filename string) (bool, error) {
	_, err := runGit(gitCmd("-C", s.config.Path, "check-ignore", "-q", "--", filename))
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &exitErr) && exitErr.ExitCode() == 1:
		return false, nil
	}
	return false, fmt.Errorf("failed to check whether %s is ignored: %w", filename, err)
}
