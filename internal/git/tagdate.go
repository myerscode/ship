package git

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"ship/internal/version"
)

// GetVersionTagDate returns the commit date of the commit a version's tag points at.
func (s *Service) GetVersionTagDate(v *version.Version) (time.Time, error) {
	tag, err := s.resolveVersionTag(v)
	if err != nil {
		return time.Time{}, err
	}
	out, err := exec.Command("git", "-C", s.config.Path, "log", "-1", "--format=%cI", tag).Output()
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get date for tag %s: %w", tag, err)
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse date for tag %s: %w", tag, err)
	}
	return t, nil
}
