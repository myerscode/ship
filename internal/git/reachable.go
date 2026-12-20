package git

import "github.com/myerscode/ship/internal/version"

// GetReachableTags returns the semantic version tags reachable from HEAD, sorted
// ascending by semver precedence with v1.0.0 and 1.0.0 counted once. A tag on an
// unmerged branch is left out, so a changelog built from it matches the history
// being released. A repository without commits has none.
func (s *Service) GetReachableTags() ([]*version.Version, error) {
	versions, _, err := s.listVersions("--merged", "HEAD")
	if err != nil {
		if _, headErr := runGit(gitCmd("-C", s.config.Path, "rev-parse", "--verify", "-q", "HEAD")); headErr != nil {
			return []*version.Version{}, nil
		}
		return nil, err
	}
	return versions, nil
}
