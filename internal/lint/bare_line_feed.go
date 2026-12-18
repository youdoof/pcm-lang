package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

const bareLineFeedMessage = "Lines %d to %d run as one statement: a line feed with no carriage return before it does not end a line. Save the file with CR LF line ends."

// BareLineFeedFindings is the input-layer check over a script's raw text.
// CALYPSO ends a line only at a carriage return, so the lines an editor
// shows between two carriage returns run as one statement (Observed, build
// 7.2.20). A run is reported only when a line after its first non-blank
// line holds statement text: leading blank lines are trimmed away, and a
// trailing blank or comment-only line adds nothing. Lines are numbered as
// syntax.Lines numbers them, so a CRLF is one line end.
func BareLineFeedFindings(source string) []Finding {
	var findings []Finding
	first, swallowed, last := 0, 0, 0
	line, start := 1, 0
	for i := 0; i <= len(source); i++ {
		if i < len(source) && source[i] != '\r' && source[i] != '\n' {
			continue
		}
		text := source[start:i]
		switch {
		case first == 0:
			if strings.TrimSpace(text) != "" {
				first = line
			}
		default:
			if swallowed == 0 && syntax.CutComment(text) != "" {
				swallowed = line
			}
			if strings.TrimSpace(text) != "" {
				last = line
			}
		}
		bare := i < len(source) && source[i] == '\n'
		if i+1 < len(source) && source[i] == '\r' && source[i+1] == '\n' {
			i++
		}
		if !bare {
			if swallowed != 0 {
				findings = append(findings, Finding{swallowed, Error, fmt.Sprintf(bareLineFeedMessage, first, last), CheckBareLineFeed})
			}
			first, swallowed, last = 0, 0, 0
		}
		line, start = line+1, i+1
	}
	return findings
}
