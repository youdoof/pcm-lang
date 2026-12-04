package lint

import (
	"regexp"
	"strings"
)

var digitLeadingName = regexp.MustCompile(`^[0-9][\pL0-9_]*$`)

func assignmentFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		_, value, found := strings.Cut(line.maskedCode, "=")
		if !found || strings.HasPrefix(value, "=") || strings.TrimSpace(value) == "" {
			continue
		}
		// A digit-leading single token is recognized as a label before assignments.
		if isJumpLabel(line.text) {
			continue
		}
		target, _, _ := strings.Cut(line.maskedCode, "=")
		target = strings.TrimSpace(target)
		if digitLeadingName.MatchString(target) {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Error,
				Message: "Assignment target " + target + " starts with a digit.",
			})
		}
		if content, ok := assignedLiteral(line); ok && isBooleanLiteral(content) {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Warning,
				Message: "The parameter holds the text \"" + content + "\", not a Boolean. Use true or false without quotes.",
			})
		}
	}
	return findings
}

// assignedLiteral returns the content of the assigned value when that value is
// exactly one string literal. Masking replaces bytes one for one, so the
// assignment's position in the masked code locates the same value in the text.
func assignedLiteral(line sourceLine) (string, bool) {
	assign := strings.IndexByte(line.maskedCode, '=')
	if assign < 0 {
		return "", false
	}
	maskedValue := strings.TrimSpace(line.maskedCode[assign+1:])
	if len(maskedValue) < 2 || strings.Trim(maskedValue, `"`) != "" {
		return "", false
	}
	textValue := strings.TrimSpace(line.text[assign+1:])
	if len(textValue) != len(maskedValue) {
		return "", false
	}
	return strings.ReplaceAll(textValue[1:len(textValue)-1], `""`, `"`), true
}

func isBooleanLiteral(content string) bool {
	return strings.EqualFold(content, "true") || strings.EqualFold(content, "false")
}
