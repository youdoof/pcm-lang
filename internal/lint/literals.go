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
