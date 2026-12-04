package lint

import "strings"

const (
	missingThenMessage      = "The if statement is missing its then."
	missingTestMessage      = "The selectCase statement is missing its test expression."
	missingConditionMessage = "The until statement is missing its condition."
)

// malformedHeaderFindings reports the three documented malformed header forms:
// an if header without then, a bare selectCase, and a bare until. Every other
// way a header line can fail blockBoundary's validity check stays ambiguous
// and silent: unterminated quoting, keyword casing, and a condition that
// begins with the assignment sign.
func malformedHeaderFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		fields := strings.Fields(line.maskedCode)
		if len(fields) == 0 {
			continue
		}
		word, tail := fields[0], fields[1:]
		switch {
		case word == ifBlock.opening && line.wellQuoted && missingThen(tail, line.maskedCode):
			findings = append(findings, Finding{line.number, Error, missingThenMessage})
		case strings.EqualFold(word, selectBlock.opening) && len(tail) == 0:
			findings = append(findings, Finding{line.number, Error, missingTestMessage})
		case strings.EqualFold(word, repeatBlock.closing) && len(tail) == 0:
			findings = append(findings, Finding{line.number, Error, missingConditionMessage})
		}
	}
	return findings
}

// missingThen mirrors blockBoundary's then shape: the header must end with
// then, allowing the compact )then form. A then in other casing keeps the
// header's validity ambiguous, so it does not count as missing.
func missingThen(tail []string, maskedCode string) bool {
	if len(tail) >= 2 && tail[len(tail)-1] == "then" {
		return false
	}
	if strings.HasSuffix(maskedCode, ")then") {
		return false
	}
	if len(tail) >= 1 && strings.EqualFold(tail[len(tail)-1], "then") {
		return false
	}
	return !strings.HasSuffix(strings.ToLower(maskedCode), ")then")
}
