package lint

import "strings"

func hasStringLiteralIndex(code string) bool {
	var starts []int
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '[':
			starts = append(starts, i+1)
		case ']':
			if len(starts) > 0 {
				start := starts[len(starts)-1]
				starts = starts[:len(starts)-1]
				if isQuotedLiteral(code[start:i]) {
					return true
				}
			}
		}
	}
	return false
}

// isQuotedLiteral recognizes masked string literals: on a well-quoted line the
// bytes inside a literal are all masked with quotes.
func isQuotedLiteral(text string) bool {
	text = strings.TrimSpace(text)
	return len(text) >= 2 && strings.Trim(text, `"`) == ""
}

// unterminatedStringFindings reports lines whose quoting does not close. After
// the comment cut at the first //, a string containing // loses its closing
// quote along with the rest of the line, so masking produces the same
// odd-quote state for that trap.
func unterminatedStringFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if line.wellQuoted {
			continue
		}
		findings = append(findings, Finding{
			Line:    line.number,
			Kind:    Error,
			Message: "This string literal has no closing quote.",
		})
	}
	return findings
}
