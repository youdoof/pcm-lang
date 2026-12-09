package lint

import (
	"regexp"
	"strings"
)

var (
	digitLeadingName = regexp.MustCompile(`^[0-9][\pL0-9_]*$`)
	plainName        = regexp.MustCompile(`^[\pL_][\pL0-9_]*$`)
)

// Statement keywords the scanner recognizes before any assignment target; a
// target starting with one is a statement head, not two names. Every word
// here is also a PCM keyword in isPCMKeyword (shape.go), which adds the
// expression-only words; the blockKind opener and closer words matched by
// blockBoundary (boundaries.go) are the subset that opens or closes a block.
var statementKeywords = []string{
	"if", "else", "endif", "for", "next", "repeat", "until",
	"selectCase", "endSelect", "case", "caseElse", "goto",
}

func isStatementKeyword(word string) bool {
	for _, keyword := range statementKeywords {
		if strings.EqualFold(word, keyword) {
			return true
		}
	}
	return false
}

func twoNameTarget(target string) bool {
	fields := strings.Fields(target)
	if len(fields) < 2 {
		return false
	}
	for _, field := range fields {
		if !plainName.MatchString(field) {
			return false
		}
	}
	return !isStatementKeyword(fields[0])
}

// digitLeadingMultiTokenTarget reports whether the target spans several
// tokens and its first one starts with a digit — the digit-leading shape no
// shipped check reaches, because the extra tokens keep the whole target from
// matching one name. Only this shape speaks beyond the shipped messages; a
// multi-token target whose first token is a valid name stays silent until
// runtime evidence covers it.
func digitLeadingMultiTokenTarget(target string) bool {
	fields := strings.Fields(target)
	return len(fields) > 1 && digitLeadingName.MatchString(fields[0])
}

// invalidTargetMessage classifies an assignment target by shape and returns
// the error message a target that is not one valid parameter name warrants,
// with false for a valid target, which stays silent. Classification reads the
// target alone, ahead of any value parsing, so one invalid target yields
// exactly one finding. The shapes with shipped messages — a digit-leading
// name, a digit-leading indexed base, two plain names — keep those messages;
// the remaining digit-leading shape gets one error stating what the invalid
// target costs: nothing is assigned, so a later read never sees the value.
func invalidTargetMessage(target string) (string, bool) {
	if plainName.MatchString(target) {
		return "", false
	}
	if digitLeadingName.MatchString(target) {
		return "Assignment target " + target + " starts with a digit.", true
	}
	if base, ok := indexedTargetBase(target); ok && digitLeadingName.MatchString(base) {
		return "The assignment target " + base + " is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", true
	}
	if twoNameTarget(target) {
		return "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", true
	}
	if digitLeadingMultiTokenTarget(target) {
		return "The assignment target " + target + " is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true
	}
	return "", false
}

// indexedTargetBase returns the name an indexed assignment target is written
// under, before the first bracket.
func indexedTargetBase(target string) (string, bool) {
	bracket := strings.IndexByte(target, '[')
	if bracket <= 0 {
		return "", false
	}
	return strings.TrimSpace(target[:bracket]), true
}

// assignmentTarget splits the masked code at the first = and reports the
// trimmed target when the line assigns a nonempty value: one = followed by
// content. A == comparison or an empty right side is not an assignment.
func assignmentTarget(maskedCode string) (string, bool) {
	target, value, found := strings.Cut(maskedCode, "=")
	if !found || strings.HasPrefix(value, "=") || strings.TrimSpace(value) == "" {
		return "", false
	}
	return strings.TrimSpace(target), true
}

func assignmentFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		target, assigned := assignmentTarget(line.maskedCode)
		if !assigned {
			continue
		}
		// A digit-leading single token is recognized as a label before assignments.
		if isJumpLabel(line.text) {
			continue
		}
		if message, invalid := invalidTargetMessage(target); invalid {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Error,
				Message: message,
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
	if !isQuotedLiteral(maskedValue) {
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
