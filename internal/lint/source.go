package lint

import "strings"

type sourceLine struct {
	number     int
	text       string // trimmed source, excluding the comment
	maskedCode string // each byte inside a quoted literal is masked with a quote
	wellQuoted bool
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
