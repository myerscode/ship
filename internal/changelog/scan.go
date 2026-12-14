package changelog

import "strings"

// line is one source line with the facts every consumer of the file needs.
type line struct {
	text    string   // line text without its terminator
	off     int      // byte offset of the line start in the original content (BOM included)
	fence   bool     // inside a fenced code block, or a fence delimiter
	heading *heading // non-nil when the line is a version entry heading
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
		ln.heading = parseHeading(text)
		lines = append(lines, ln)
		off = next
	}
	return lines, bom, eol
}
