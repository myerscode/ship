package git

// IsDetachedHead reports whether HEAD points at a commit instead of a branch.
func (s *Service) IsDetachedHead() bool {
	_, err := runGit(gitCmd("-C", s.config.Path, "symbolic-ref", "--quiet", "HEAD"))
	return err != nil
}

// DetachedHeadWarning is the message logged when releasing from a detached HEAD.
const DetachedHeadWarning = "HEAD is detached (not on a branch): the release commit and tag will not be on any branch; create or switch to a branch if you want to keep the work"
