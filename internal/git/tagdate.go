package git

import (
	"fmt"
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
// the version string. When both "1.0.0" and "v1.0.0" exist the one HEAD can reach
// wins (the unprefixed one when both or neither can), the rule resolveVersionTag
// uses to pick the tag the entry's commits come from.
func (s *Service) GetTagDates() (map[string]time.Time, error) {
	out, err := forEachTagRef(s.config.Path, "refs/tags")
	if err != nil {
		return nil, fmt.Errorf("failed to get tag dates: %w", err)
	}
	byName := make(map[string]time.Time)
	type named struct{ name, key string }
	var tags []named
	for _, rec := range parseTagDates(out) {
		v, err := version.Parse(rec.name)
		if err != nil {
			continue
		}
		byName[rec.name] = rec.date
		tags = append(tags, named{rec.name, v.String()})
	}
	var reachable map[string]bool // listed only when a version has both forms
	dates := make(map[string]time.Time, len(tags))
	for _, tag := range tags {
		key := tag.key
		plain, hasPlain := byName[key]
		prefixed, hasPrefixed := byName["v"+key]
		switch {
		case hasPlain && hasPrefixed:
			if reachable == nil {
				var err error
				if reachable, err = s.reachableTags(); err != nil {
					return nil, err
				}
			}
			if !reachable[key] && reachable["v"+key] {
				dates[key] = prefixed
			} else {
				dates[key] = plain
			}
		case hasPlain:
			dates[key] = plain
		case hasPrefixed:
			dates[key] = prefixed
		default: // another spelling that still parses as this version
			dates[key] = byName[tag.name]
		}
	}
	return dates, nil
}

// LoadTagCache reads the tag names the service caches for resolving versions to
// tags. Call it before using the service from several goroutines: the cache is
// filled on first use without a lock.
func (s *Service) LoadTagCache() error {
	// The zero version names no real tag; only the cache fill matters here.
	_, err := s.resolveVersionTag(&version.Version{})
	if s.tagNames == nil {
		return err
	}
	return nil
}
