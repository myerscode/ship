package git

import (
	"fmt"
	"strings"

	"github.com/myerscode/ship/internal/version"
)

// existingTag returns the name of a tag for v, with or without the v prefix, searching
// every tag in the repository (not only those merged into HEAD). It returns "" when none exists.
func (s *Service) existingTag(v *version.Version) (string, error) {
	for _, name := range []string{v.String(), "v" + v.String()} {
		out, err := runGit(gitCmd("-C", s.config.Path, "for-each-ref", "--format=%(refname)", tagRef(name)))
		if err != nil {
			return "", fmt.Errorf("failed to look up tag %s: %w", name, err)
		}
		// for-each-ref matches by prefix, so compare the full ref name.
		for _, line := range strings.Fields(string(out)) {
			if line == tagRef(name) {
				return name, nil
			}
		}
	}
	return "", nil
}

// TagExists reports whether a tag for v (X.Y.Z or vX.Y.Z) exists anywhere in the repository.
func (s *Service) TagExists(v *version.Version) (bool, error) {
	name, err := s.existingTag(v)
	return name != "", err
}

// EnsureTagFree returns an error naming the existing tag when v is already tagged. The check
// covers all tags, so it also catches a tag that lives only on another branch.
func (s *Service) EnsureTagFree(v *version.Version) error {
	name, err := s.existingTag(v)
	if err != nil {
		return err
	}
	if name != "" {
		return fmt.Errorf("tag %s already exists (it may be on another branch that is not merged into HEAD); "+
			"delete it or choose another version with --force-bump --bump-version", name)
	}
	return nil
}
