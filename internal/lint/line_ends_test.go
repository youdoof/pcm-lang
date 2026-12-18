package lint

import "testing"

// CALYPSO ends a line at a carriage return (SRC-CLS-03), so a line ends at
// CR, CRLF, or LF. A CRLF counts once, so line numbers stay the ones an
// editor shows. These cases pin the full findings of a source whose lines a
// lone CR separates.
func TestLineEndsAnalyze(t *testing.T) {
	strayNext := func(line int) Finding {
		return Finding{line, Error, strayNextMessage, CheckNextWithoutFor}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a lone CR ends a line", "count = 1\rnext", []Finding{strayNext(2)}},
		{"a CR-only block is read line by line", "count = 1\rif count > 0 then\rcount = 2\rendif\r", nil},
		{"a CR-only block keeps its pairing", "if count > 0 then\rcount = 2\r", []Finding{
			{1, Error, "Missing endif for this if block.", CheckUnclosedBlock},
		}},
		{"a CRLF counts once", "count = 1\r\nnext\r\n", []Finding{strayNext(2)}},
		{"CR LF LF is a line, a blank line, then the next", "count = 1\r\n\nnext", []Finding{strayNext(3)}},
		{"LF CR is a line end then a blank line", "count = 1\n\rnext", []Finding{strayNext(3)}},
		{"mixed line ends number like an editor", "a = 1\rb = 2\nc = 3\r\nnext", []Finding{strayNext(4)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
