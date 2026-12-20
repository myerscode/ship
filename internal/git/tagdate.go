package git

import (
	"fmt"
	"strings"
	"time"

	"github.com/myerscode/ship/internal/version"
)

// GetVersionTagDate returns when a version was tagged: the tagger date of an
// annotated tag, or the commit date for a lightweight tag (and for an annotated
// tag that has no tagger line).
func (s *Service) GetVersionTagDate(v *version.Version) (time.Time, error) {
	tag, err := s.resolveVersionTag(v)
	if err != nil {
		return time.Time{}, err
	}
	out, err := forEachTagRef(s.config.Path, "refs/tags/"+tag)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get date for tag %s: %w", tag, err)
	}
	for _, rec := range parseTagDates(out) {
		if rec.name == tag {
			return rec.date, nil
		}
	}
	return time.Time{}, fmt.Errorf("failed to get date for tag %s: no tagger date and no commit date to fall back on", tag)
}

// GetTagDates returns the tag date of every semver tag in one git call, keyed by
// the version string. When both "1.0.0" and "v1.0.0" exist the unprefixed one wins,
// matching resolveVersionTag.
func (s *Service) GetTagDates() (map[string]time.Time, error) {
	out, err := forEachTagRef(s.config.Path, "refs/tags")
	if err != nil {
		return nil, fmt.Errorf("failed to get tag dates: %w", err)
	}
	dates := make(map[string]time.Time)
	prefixed := make(map[string]bool)
	for _, rec := range parseTagDates(out) {
		v, err := version.Parse(rec.name)
		if err != nil {
			continue
		}
		key := v.String()
		isPrefixed := strings.HasPrefix(rec.name, "v")
		if _, seen := dates[key]; seen && isPrefixed && !prefixed[key] {
			continue
		}
		dates[key] = rec.date
		prefixed[key] = isPrefixed
	}
	return dates, nil
}
