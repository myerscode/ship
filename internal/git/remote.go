package git

import (
	"fmt"
	"strings"
)

// OriginRemote is the remote ship pushes tags to; it is not configurable.
const OriginRemote = "origin"

// RequireOrigin returns an error when the repository has no remote named origin.
func (s *Service) RequireOrigin() error {
	out, err := runGit(gitCmd("-C", s.config.Path, "remote", "get-url", OriginRemote))
	if err != nil || strings.TrimSpace(string(out)) == "" {
		return fmt.Errorf("cannot push: this repository has no remote named %q (ship always pushes to %q; add it with 'git remote add %s <url>')", OriginRemote, OriginRemote, OriginRemote)
	}
	return nil
}
