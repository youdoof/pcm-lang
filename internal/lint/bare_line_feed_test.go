package lint

import (
	"fmt"
	"testing"
)

// CALYPSO ends a line only at a carriage return, so a line feed with no
// carriage return before it joins the next line to the statement before it
// (Observed, build 7.2.20). The input-layer check reads the raw text: one
// finding per merged run, at its first swallowed line, numbered the way an
// editor numbers lines.
func TestBareLineFeedFindings(t *testing.T) {
	merged := func(line, first, last int) Finding {
		return Finding{line, Error, fmt.Sprintf("Lines %d to %d run as one statement: a line feed with no carriage return before it does not end a line. Save the file with CR LF line ends.", first, last), CheckBareLineFeed}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"two LF lines run as one statement", "v = 1\nw = 2", []Finding{merged(2, 1, 2)}},
		{"CRLF lines are silent", "v = 1\r\nw = 2\r\n", nil},
		{"an empty file is silent", "", nil},
		{"an LF-only file draws exactly one", "a = 1\nb = 2\nc = 3\n", []Finding{merged(2, 1, 3)}},
		{"a trailing LF is silent", "v = 1\r\nw = 2\n", nil},
		{"CR LF LF then a statement is silent", "v = 1\r\n\nw = 2\r\n", nil},
		{"blank LF lines are silent", "v = 1\r\n\n\nw = 2\r\n", nil},
		{"whitespace-only lines count as blank", " \t\nv = 1\r\n", nil},
		{"an LF before a comment-only line is silent", "v = 1\n// note\r\n", nil},
		{"a trailing comment swallows the next line", "x = 1 // c\ny = 2\r\n", []Finding{merged(2, 1, 2)}},
		{"a comment-only line swallows the next line", "// c\ny = 2\r\n", []Finding{merged(2, 1, 2)}},
		{"leading blank lines do not start the run", "\na = 1\nb = 2", []Finding{merged(3, 2, 3)}},
		{"the run spans to its last non-blank line", "a = 1\nb = 2\n\n// c\r\n", []Finding{merged(2, 1, 4)}},
		{"one finding per merged run", "a = 1\nb = 2\r\nc = 3\r\nd = 4\ne = 5\r\n", []Finding{merged(2, 1, 2), merged(5, 4, 5)}},
		{"a lone CR ends a run and a line", "a = 1\rb = 2\nc = 3", []Finding{merged(3, 2, 3)}},
		{"LF CR is a blank line then a line end", "count = 1\n\rnext", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, BareLineFeedFindings(test.source), test.want)
		})
	}
}
