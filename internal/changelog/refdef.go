package changelog

import (
	"regexp"
	"strings"
)

var refDefRegex = regexp.MustCompile(`^ {0,3}\[([^\]]+)\]:[ \t]*<?([^\s>]+)`)

// ResolveRef finds the footer definition a heading without an inline link
// points at ("## [2.0.0][]", "## [1.0.0][v1]" or a bare "## [Unreleased]") and
// keeps its line in RefDef, so output that carries the entry without the file's
// footer can still carry the link. Parsed and generated text is not changed.
func (e *ChangelogEntry) ResolveRef(footer string) {
	e.RefDef = ""
	if e.Link != "" || footer == "" {
		return
	}
	var labels []string
	if inner := strings.Trim(e.Ref, "[]"); inner != "" {
		labels = []string{inner}
	} else {
		labels = []string{e.DisplayVersion(), "v" + e.DisplayVersion()}
	}
	for _, line := range strings.Split(footer, "\n") {
		m := refDefRegex.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, l := range labels {
			if strings.EqualFold(strings.Join(strings.Fields(m[1]), " "), strings.Join(strings.Fields(l), " ")) {
				e.RefDef = strings.TrimRight(line, " \t\r")
				return
			}
		}
	}
}

// refTarget returns the link target of a definition line, or "".
func refTarget(def string) string {
	if m := refDefRegex.FindStringSubmatch(def); m != nil {
		return m[2]
	}
	return ""
}
