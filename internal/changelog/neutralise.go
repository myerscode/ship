package changelog

import (
	"regexp"
	"strings"
)

var (
	headingStartRegex = regexp.MustCompile(`^#{1,6}(?:[ \t]|$)`)
	setextLineRegex   = regexp.MustCompile(`^(?:=+|-+)[ \t]*$`)
	blockPrefixRegex  = regexp.MustCompile(`^(?:>|[-*+][ \t]|\d{1,9}[.)][ \t])`)
)

// neutraliseMarkdown makes text from a commit inert in a changelog. Left alone, a
// body line could start a heading (a fake release), a link-reference definition
// (taking over every `[1.0.0]` link), a setext underline, a block-level HTML tag
// or an HTML comment that hides the entries after it. Only generated text goes
// through here: parsed text is kept verbatim so a reformat stays byte-stable.
// Lines inside a fenced code block are literal and stay as they are.
func neutraliseMarkdown(text string) string {
	if text == "" {
		return text
	}
	lines := strings.Split(text, "\n")
	fence := ""
	for i, l := range lines {
		if fence != "" {
			if closesFence(l, fence) {
				fence = ""
			}
			continue
		}
		if m := opensFence(l); m != "" {
			fence = m
			continue
		}
		lines[i] = neutraliseLine(l)
	}
	return strings.Join(lines, "\n")
}

// leadingFenceIndent returns the text of l after its indent, and false when the
// indent is 4 columns or more (such a line is code, never a fence delimiter).
func leadingFenceIndent(l string) (string, bool) {
	rest := strings.TrimLeft(l, " \t")
	lead := l[:len(l)-len(rest)]
	return rest, len(lead) < 4 && !strings.Contains(lead, "\t")
}

// opensFence returns the marker of a code fence that l opens, or "".
func opensFence(l string) string {
	rest, ok := leadingFenceIndent(l)
	if !ok {
		return ""
	}
	m := fenceMarker(rest)
	if m == "" || (m[0] == '`' && strings.Contains(rest[len(m):], "`")) {
		return ""
	}
	return m
}

// closesFence reports whether l closes a fence opened with marker.
func closesFence(l, marker string) bool {
	rest, ok := leadingFenceIndent(l)
	if !ok {
		return false
	}
	m := fenceMarker(rest)
	return m != "" && m[0] == marker[0] && len(m) >= len(marker) && strings.TrimSpace(rest[len(m):]) == ""
}

// neutraliseLine escapes what would start a block at the first column of l
// (after any quote or list markers), and every HTML comment opener.
func neutraliseLine(l string) string {
	// An entity cannot be cancelled by a backslash already in the text.
	l = strings.ReplaceAll(l, "<!--", "&lt;!--")
	pos := len(l) - len(strings.TrimLeft(l, " \t"))
	for {
		rest := l[pos:]
		m := blockPrefixRegex.FindString(rest)
		if m == "" {
			break
		}
		pos += len(m)
		pos += len(l[pos:]) - len(strings.TrimLeft(l[pos:], " \t"))
	}
	rest := l[pos:]
	escape := headingStartRegex.MatchString(rest) || setextLineRegex.MatchString(rest)
	switch {
	case strings.HasPrefix(rest, "<") && len(rest) > 1 && strings.ContainsRune("/!?abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", rune(rest[1])):
		escape = true
	case strings.HasPrefix(rest, "["):
		escape = !strings.Contains(rest, "]") || strings.Contains(rest, "]:")
	}
	if escape {
		return l[:pos] + `\` + rest
	}
	return l
}
