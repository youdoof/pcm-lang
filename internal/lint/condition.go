package lint

import (
	"regexp"
	"strings"

	"pcm-lang/internal/syntax"
)

// conditionEqualsMessage states the defect and the fix. The runtime outcome
// of the shape is not supported by the manual or an observed build, so the
// message makes no runtime claim; the guide carries the unverified prose
// instead (docs/lint.md, "Single = in a condition").
const conditionEqualsMessage = "This condition uses a single = where PCM compares with ==. Replace = with ==."

// conditionBareLiteralMessage states the bare non-Boolean condition defect
// (docs/grammar.md, quirk 2). That a number is a number and quoted text is
// text is Documented (the manual's value classes), so the message can state
// what the shape cannot be; the outcome of running one is not stated here.
const conditionBareLiteralMessage = "This condition is a single literal, which cannot be a Boolean test. Compare it with a comparison operator, or use a Boolean expression."

var decimalLiteral = regexp.MustCompile(`^[0-9]+(\.[0-9]*)?$`)

// conditionShapeFindings reports the condition-validity findings over the
// parsed condition slots: a lone = where the comparison operators require
// == (the shipped single-= check), and a bare literal that cannot be a
// Boolean test (quirk 2). The if condition travels in the tree as the
// parser's slot — the text between if and the first then — so the check
// reads the slot instead of scanning the whole line, and the text after
// then no longer draws a condition finding. A slot the parser carried as a
// tree is judged from the tree; one it rejected — a lone = among them, and
// a merged operator pair — is judged from its masked text. The glued-keyword lines the
// parser reads as commands keep the masked-token scan: their condition
// shape is still only visible as text. As everywhere in the shipped
// machinery, a line whose quoting is unreliable stays silent, and one line
// reports at most once: each statement is its own line and reports once.
func conditionShapeFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	report := func(line int, check Check, message string) {
		findings = append(findings, Finding{line, Error, message, check})
	}
	slotCheck := func(stmt *syntax.Stmt) {
		if root := stmt.CondExpr; root != nil {
			// A parsed slot holds no lone = and no merged pair: neither is
			// an operator the expression parser accepts. A bare literal is
			// a tree that is one number or one string.
			if root.Kind == syntax.NumberExpr || root.Kind == syntax.StringExpr {
				report(stmt.Line, CheckNonBooleanCondition, conditionBareLiteralMessage)
			}
			return
		}
		condition := stmt.Condition
		if _, merged := mergedOperatorFinding(stmt); merged {
			// Quirk 44 names a merged pair such as =< or =- instead.
			return
		}
		if conditionHasBareEquals(condition) {
			report(stmt.Line, CheckSingleEqualsInCondition, conditionEqualsMessage)
			return
		}
		if conditionIsBareLiteral(condition) {
			report(stmt.Line, CheckNonBooleanCondition, conditionBareLiteralMessage)
		}
	}
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		switch {
		case stmt.Kind == syntax.If || stmt.Kind == syntax.Until:
			// The condition slots: an if header's condition and an until
			// closer's condition.
			slotCheck(stmt)
		case stmt.Kind == syntax.Expression && stmt.Degraded:
			// A glued keyword (`if(a = b) then`): the masked-token scan
			// over the statement's own line, which is what reproduces the
			// shipped findings for them.
			line, ok := statementLine(stmt)
			if !ok {
				return
			}
			if _, merged := mergedOperatorFinding(stmt); merged {
				return
			}
			scan := scanShape(line.maskedCode)
			for _, start := range conditionStarts(scan.tokens) {
				if hasBareEquals(scan.tokens[start:]) {
					report(line.number, CheckSingleEqualsInCondition, conditionEqualsMessage)
					break // one report per line, like the other line-level checks
				}
			}
		}
	})
	return findings
}

// conditionHasBareEquals reports whether a parsed condition slot holds a
// lone = operator with an operand before it. Masking keeps the quoted
// strings from contributing operators, and a condition whose quoting the
// mask cannot close stays silent.
func conditionHasBareEquals(condition string) bool {
	masked, ok := maskStrings(condition)
	if !ok {
		return false
	}
	return hasBareEquals(scanShape(masked).tokens)
}

// conditionIsBareLiteral reports whether a condition slot is exactly one
// bare literal: a plain decimal number or one quoted string (quirk 2). A
// condition that is one bare literal cannot be a Boolean test — the
// manual's value classes are Documented — while a name may hold a Boolean
// at run time and stays silent, and so does everything the mask cannot
// read reliably. A leading sign is the unary - operator, so a signed
// number is an expression, not a bare literal.
func conditionIsBareLiteral(condition string) bool {
	trimmed := strings.TrimSpace(condition)
	if trimmed == "" {
		return false
	}
	masked, ok := maskStrings(trimmed)
	if !ok {
		return false
	}
	if isQuotedLiteral(masked) {
		return true
	}
	return decimalLiteral.MatchString(masked)
}

// conditionStarts reports the token indexes where a condition begins: after
// the leading keyword when the line leads with if (whose condition the then
// keyword must close), until, or repeat (whose condition the until keyword
// must open).
func conditionStarts(tokens []shapeToken) []int {
	if len(tokens) == 0 || tokens[0].kind != shapeName {
		return nil
	}
	var starts []int
	switch strings.ToLower(tokens[0].text) {
	case "if":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "then") {
				starts = append(starts, 1)
				break
			}
		}
	case "until":
		starts = append(starts, 1)
	case "repeat":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "until") {
				starts = append(starts, i+1)
				break
			}
		}
	}
	return starts
}

// hasBareEquals reports whether the tokens hold a lone = operator with an
// operand before it. The tokenizer merges == into one token, so a lone = is
// exactly the shape the comparison operators do not include. A lone = that
// starts the condition has no left operand at all; the malformed-header
// checks own that shape, so the scan starts after the first token.
func hasBareEquals(tokens []shapeToken) bool {
	for i := 1; i < len(tokens); i++ {
		token := tokens[i]
		if token.kind == shapeOperator && token.text == "=" {
			return true
		}
	}
	return false
}
