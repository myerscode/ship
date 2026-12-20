package changelog

import "time"

// knownDateLayouts are the date formats ship reads from a changelog heading,
// after the configured changelog-date-format. The parser, --validate and the
// dateFormat template function all use this one list so they cannot disagree.
var knownDateLayouts = []string{
	"January 2, 2006",
	"Jan 2, 2006",
	"2006-01-02",
	"2 January 2006",
	"02 Jan 2006",
	"02/01/2006",
	time.RFC3339,
}

// dateLayouts returns the configured changelog-date-format followed by the known layouts.
func dateLayouts() []string {
	return append([]string{dateLayout()}, knownDateLayouts...)
}

// parseDate parses text with the first layout that reads it.
func parseDate(text string) (time.Time, bool) {
	for _, layout := range dateLayouts() {
		if t, err := time.Parse(layout, text); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
