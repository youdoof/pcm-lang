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
		target, value, found := strings.Cut(line.maskedCode, "=")
		target = strings.TrimSpace(target)
		if !found || !digitLeadingName.MatchString(target) || strings.HasPrefix(value, "=") || strings.TrimSpace(value) == "" {
			continue
		}
		// A digit-leading single token is recognized as a label before assignments.
		if isJumpLabel(line.text) {
			continue
		}
		findings = append(findings, Finding{
			Line:    line.number,
			Kind:    Error,
			Message: "Assignment target " + target + " starts with a digit.",
		})
	}
	return findings
}
