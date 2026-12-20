package lint

import (
	"pcm-lang/internal/syntax"
	"regexp"
	"strings"
)

var plainName = regexp.MustCompile(`^[\pL_][\pL0-9_]*$`)

// digitLeadingName reports whether text is one blank-free token whose first
// character is an ASCII digit. A parameter name cannot start with a digit
// (pp. 1-10, 1-60), whatever follows it: letters, a comma, a period, or a
// sign, so the rest of the token does not change the verdict.
func digitLeadingName(text string) bool {
	return text != "" && text[0] >= '0' && text[0] <= '9' && len(strings.Fields(text)) == 1
}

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
	return len(fields) > 1 && digitLeadingName(fields[0])
}

// digitLeadingTargetMessage is the digit-leading target's message, shared by
// the plain target and the indexed base so both name the same defect and the
// same fix.
func digitLeadingTargetMessage(name string) string {
	return "The assignment target " + name + " is not a valid parameter name; parameter names cannot start with a digit. Rename the target."
}

// invalidTargetMessage classifies an assignment target by shape and returns
// the error message a target that is not one valid parameter name warrants,
// with false for a valid target, which stays silent. Classification reads the
// target alone, ahead of any value parsing, so one invalid target yields
// exactly one finding. The shapes with shipped messages — a digit-leading
// name, a digit-leading indexed base, two plain names — keep those messages;
// the remaining digit-leading shape gets one error stating what the invalid
// target costs: nothing is assigned, so a later read never sees the value.
func invalidTargetMessage(target string) (string, Check, bool) {
	if plainName.MatchString(target) {
		return "", "", false
	}
	if base, ok := indexedTargetBase(target); ok && digitLeadingName(base) {
		return digitLeadingTargetMessage(base), CheckDigitLedTarget, true
	}
	if digitLeadingName(target) {
		return digitLeadingTargetMessage(target), CheckDigitLedTarget, true
	}
	if twoNameTarget(target) {
		return "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", CheckTwoNameTarget, true
	}
	if digitLeadingMultiTokenTarget(target) {
		return "The assignment target " + target + " is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget, true
	}
	if sign, ok := targetSign(target); ok {
		return signedTargetMessage(target, sign), CheckSignedTarget, true
	}
	return "", "", false
}

// targetSign returns the first + or - the target text carries outside its
// index brackets. In a value or a condition both characters are operators,
// so no expression can spell a name that contains one; a sign inside the
// brackets belongs to the index expression and is not part of the name.
func targetSign(target string) (byte, bool) {
	depth := 0
	for i := 0; i < len(target); i++ {
		switch c := target[i]; {
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		case (c == '+' || c == '-') && depth == 0:
			return c, true
		}
	}
	return 0, false
}

// signedTargetMessage is the error for a target that carries a + or -
// outside its index. It states the defect and the fix; whether CALYPSO
// stores the value under that text is left to the guide.
func signedTargetMessage(target string, sign byte) string {
	return "The assignment target " + target + " contains " + string(sign) +
		", which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores."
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

// assignmentFindings evaluates the assignment checks over the parsed tree.
// A clean assignment carries its target, index, and value as structure: the
// parser validated the target before recording it, so the invalid-target
// classification has nothing left to say for one, and the quoted-Boolean
// check reads the parsed value expression. A statement the parser did not
// read as an assignment attempt — a clean expression, an elseif line, a
// label — is not an assignment, and the first-= cut has nothing to classify
// there; the cut artifacts that produced it (a comparison tail such as
// `5 >= KM` cut inside >=) retired with the flip. A degraded line whose
// classification matched the assignment form — the mis-shaped targets the
// parser rejected — keeps the first-= cut, which is what reproduces the
// shipped messages for it (the two-name target, the digit-leading targets).
func assignmentFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || stmt.Kind == syntax.Label {
			return
		}
		if stmt.Kind == syntax.Assignment {
			// The tree carries only parser-validated targets, and every shape
			// invalidTargetMessage classifies requires a target the parser
			// would have rejected. What a mis-shaped target reports is read
			// from the degraded assignment-shaped lines below.
			if content, ok := literalValue(stmt.Value); ok && isBooleanLiteral(content) {
				findings = append(findings, quotedBooleanFinding(stmt.Line, content))
			}
			return
		}
		if !stmt.AssignmentShaped || stmt.Split != syntax.SplitPlain {
			// A line the first-= split reads otherwise than its spelling
			// belongs to the split finding (quirk 42).
			return
		}
		if target, assigned := assignmentTarget(line.maskedCode); assigned {
			if message, check, invalid := invalidTargetMessage(target); invalid {
				findings = append(findings, Finding{stmt.Line, Error, message, check})
			}
		}
		if content, ok := assignedLiteral(line); ok && isBooleanLiteral(content) {
			findings = append(findings, quotedBooleanFinding(stmt.Line, content))
		}
	})
	return findings
}

// literalValue returns the content of a parsed value when that value is
// exactly one string literal, with the doubled-quote escape undone.
func literalValue(value *syntax.Expr) (string, bool) {
	if value == nil || value.Kind != syntax.StringExpr {
		return "", false
	}
	content := value.Text[1 : len(value.Text)-1]
	return strings.ReplaceAll(content, `""`, `"`), true
}

// quotedBooleanFinding builds the quoted-Boolean warning for one literal
// content; the message is composed inline in production, so the literal
// lives here.
func quotedBooleanFinding(line int, content string) Finding {
	return Finding{line, Warning, "The parameter holds the text \"" + content + "\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean}
}

// assignedLiteral returns the content of the assigned value when that value is
// exactly one string literal. Masking replaces bytes one for one, so the
// assignment's position in the masked code locates the same value in the text,
// and the trimmed views of the two strings have the same length by
// construction.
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
	return strings.ReplaceAll(textValue[1:len(textValue)-1], `""`, `"`), true
}

func isBooleanLiteral(content string) bool {
	return strings.EqualFold(content, "true") || strings.EqualFold(content, "false")
}
