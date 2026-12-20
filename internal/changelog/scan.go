package changelog

import "strings"

// line is one source line with the facts every consumer of the file needs.
type line struct {
	text    string   // line text without its terminator
	off     int      // byte offset of the line start in the original content (BOM included)
	fence   bool     // inside a fenced code block, or a fence delimiter
	heading *heading // non-nil when the line is a version entry heading
	// underline marks the "====" / "----" line of a Setext heading; the heading
	// is on the line above and the underline carries no content of its own.
	underline bool
}

// scanLines splits content into lines once; Parse, the insertion logic and the
// reformat verification all work from these tokens so they cannot disagree.
// It reports whether the content starts with a BOM and its dominant line ending.
func scanLines(content string) (lines []line, bom bool, eol string) {
	const bomStr = "\uFEFF"
	base := 0
	if strings.HasPrefix(content, bomStr) {
		bom = true
		base = len(bomStr)
	}
	crlf := strings.Count(content, "\r\n")
	eol = "\n"
	if crlf > 0 && crlf*2 > strings.Count(content, "\n") {
		eol = "\r\n"
	}

	var fenceMark string // the open fence's marker ("```" or "~~~"), empty outside a fence
	for off := base; off < len(content); {
		end := strings.IndexByte(content[off:], '\n')
		next := len(content)
		text := content[off:]
		if end >= 0 {
			text = content[off : off+end]
			next = off + end + 1
		}
		text = strings.TrimSuffix(text, "\r")
		ln := line{text: text, off: off}
		if delim, open := fenceStep(fenceMark, text); delim {
			ln.fence = true
			fenceMark = open
		} else if fenceMark != "" {
			ln.fence = true
		} else {
			ln.heading = parseHeading(text)
		}
		lines = append(lines, ln)
		off = next
	}
	for i := 0; i+1 < len(lines); i++ {
		u := lines[i+1]
		if lines[i].fence || lines[i].heading != nil || u.fence || !setextUnderlineRegex.MatchString(u.text) {
			continue
		}
		level := 1
		if u.text[0] == '-' {
			level = 2
		}
		if h := parseHeadingText(lines[i].text, level); h != nil {
			lines[i].heading = h
			lines[i+1].underline = true
		}
	}
	return lines, bom, eol
}

// fenceStep advances the fenced-code-block state over one line. open is the
// marker of the fence currently open ("" outside one). It reports whether the
// line is a fence delimiter and the marker open after the line.
func fenceStep(open, text string) (delim bool, now string) {
	mark := fenceMarker(text)
	if mark == "" {
		return false, open
	}
	info := strings.TrimLeft(text, " \t")[len(mark):]
	if open == "" {
		// An info string after a backtick fence cannot itself contain a backtick.
		if mark[0] == '`' && strings.Contains(info, "`") {
			return false, open
		}
		return true, mark
	}
	// Only a marker of the same character, at least as long and followed by
	// nothing but spaces closes the fence; "```go" inside a block is content.
	if mark[0] == open[0] && len(mark) >= len(open) && strings.TrimSpace(info) == "" {
		return true, ""
	}
	return false, open
}

// closeFences appends a closing fence line to text when it ends inside an open
// fenced code block, so what follows it in the file is not swallowed.
func closeFences(text string) string {
	open := ""
	for _, l := range strings.Split(text, "\n") {
		_, open = fenceStep(open, l)
	}
	if open == "" {
		return text
	}
	return text + "\n" + open
}

// fenceMarker returns the leading run of backticks or tildes (3 or more) of a
// possible fence delimiter line, or "" when the line is not one.
func fenceMarker(text string) string {
	t := strings.TrimLeft(text, " \t")
	if len(t) < 3 || (t[0] != '`' && t[0] != '~') {
		return ""
	}
	n := 0
	for n < len(t) && t[n] == t[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return t[:n]
}

// ToEOL rewrites every line ending in text to eol ("\n" or "\r\n").
func ToEOL(text, eol string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if eol == "\r\n" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// Restore re-applies the file's original BOM and line ending to rendered text.
func (c *Changelog) Restore(text string) string {
	text = ToEOL(text, c.EOL)
	if c.BOM && !strings.HasPrefix(text, "\uFEFF") {
		text = "\uFEFF" + text
	}
	return text
}
