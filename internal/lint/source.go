package lint

import "strings"

type sourceLine struct {
	number     int
	text       string // trimmed source, excluding the comment
	maskedCode string // each byte inside a quoted literal is masked with a quote
	wellQuoted bool
}

func sourceLines(source string) []sourceLine {
	var lines []sourceLine
	for number, line := range strings.Split(source, "\n") {
		text, _, _ := strings.Cut(line, "//")
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		maskedCode, wellQuoted := maskStrings(text)
		lines = append(lines, sourceLine{number + 1, text, maskedCode, wellQuoted})
	}
	return lines
}

func isJumpLabel(text string) bool {
	if text[0] >= '0' && text[0] <= '9' && isSinglePCMToken(text) {
		return true
	}
	label, suffix, hasColon := strings.Cut(text, ":")
	if !hasColon || suffix != "" || strings.Contains(label, "(") || !isSinglePCMToken(label) {
		return false
	}
	// The script scanner recognizes these block openers before looking for labels.
	lower := strings.ToLower(label)
	return !strings.HasPrefix(lower, ifBlock.opening+" ") &&
		!strings.HasPrefix(lower, forBlock.opening+" ") &&
		!strings.HasPrefix(lower, repeatBlock.opening) &&
		!strings.HasPrefix(lower, strings.ToLower(selectBlock.opening))
}

func isSinglePCMToken(text string) bool {
	// The script scanner's token separator is any character at or below space.
	return len(strings.FieldsFunc(text, func(r rune) bool { return r <= ' ' })) == 1
}

func maskStrings(text string) (string, bool) {
	if !strings.Contains(text, `"`) {
		return text, true
	}
	maskedCode := []byte(text)
	inString := false
	for i := 0; i < len(text); i++ {
		if text[i] == '"' {
			if inString && i+1 < len(text) && text[i+1] == '"' {
				i++
				continue
			}
			inString = !inString
		} else if inString {
			maskedCode[i] = '"'
		}
	}
	return string(maskedCode), !inString
}
