package lint

import "strings"

// Line-level shape checks on expressions. A shape check recognizes the literal
// form of a line — tokens, signs, and grouping structure — without evaluating
// values (see GLOSSARY.md, "shape check"). The scan below is the shared
// machinery for these checks and for the later precedence warnings: it records
// the parenthesis group each token of a line's masked code sits in.

type shapeKind int

const (
	shapeName shapeKind = iota
	shapeLiteral
	shapeOperator
	shapeOpen       // (
	shapeClose      // )
	shapeComma      // , separates the arguments of one call
	shapeIndexOpen  // [
	shapeIndexClose // ]
)

type shapeToken struct {
	kind  shapeKind
	text  string
	level int  // the parenthesis group the token sits in
	unary bool // for + and -: the token signs the following operand
}

// isPCMKeyword reports whether the name opens or closes an expression instead
// of ending an operand. Keyword recognition is case-insensitive, like the
// shipped block scan.
func isPCMKeyword(name string) bool {
	switch strings.ToLower(name) {
	case "if", "then", "else", "elseif", "endif", "for", "to", "step", "next",
		"repeat", "until", "selectcase", "case", "caseelse", "endselect", "goto",
		"and", "or", "not":
		return true
	}
	return false
}

// endsOperand reports whether the tokens so far end with a complete operand,
// making a following + or - a binary operator rather than a sign.
func endsOperand(tokens []shapeToken) bool {
	if len(tokens) == 0 {
		return false
	}
	switch last := tokens[len(tokens)-1]; last.kind {
	case shapeLiteral, shapeClose, shapeIndexClose:
		return true
	case shapeName:
		return !isPCMKeyword(last.text)
	}
	return false
}

// scanShape tokenizes masked code with the expression tokenizer and reports
// whether the line's parentheses balance. Unrecognized bytes, such as the
// quote characters masking leaves behind, are skipped.
func scanShape(masked string) (tokens []shapeToken, balanced bool) {
	balanced = true
	level := 0
	for i := 0; i < len(masked); {
		switch masked[i] {
		case '(':
			tokens = append(tokens, shapeToken{kind: shapeOpen, text: "(", level: level})
			level++
			i++
			continue
		case ')':
			if level == 0 {
				balanced = false
			} else {
				level--
			}
			tokens = append(tokens, shapeToken{kind: shapeClose, text: ")", level: level})
			i++
			continue
		}
		matches := expressionToken.FindStringSubmatch(masked[i:])
		if matches == nil {
			i++
			continue
		}
		token := shapeToken{text: matches[0], level: level}
		switch {
		case matches[1] != "":
			token.kind = shapeName
			switch strings.ToLower(token.text) {
			case "and", "or", "not":
				// The logical operators group like the operators they are.
				token.kind = shapeOperator
			}
		case matches[2] != "":
			token.kind = shapeLiteral
		case token.text == ",":
			token.kind = shapeComma
		case token.text == "[":
			token.kind = shapeIndexOpen
		case token.text == "]":
			token.kind = shapeIndexClose
		default:
			token.kind = shapeOperator
		}
		if token.kind == shapeOperator && (token.text == "+" || token.text == "-") {
			token.unary = !endsOperand(tokens)
		}
		tokens = append(tokens, token)
		i += len(token.text)
	}
	if level != 0 {
		balanced = false
	}
	return tokens, balanced
}

// mixesComparisonAndAdditive reports whether a comparison operator and a
// binary + or - share one parenthesis group between commas. That is the shape
// the documented one-level left-to-right grouping leaves ambiguous; comma-
// separated call arguments are separate expressions and never mix.
func mixesComparisonAndAdditive(tokens []shapeToken) bool {
	comparisons := make([]bool, 1)
	additives := make([]bool, 1)
	for _, token := range tokens {
		switch token.kind {
		case shapeOpen:
			comparisons = append(comparisons, false)
			additives = append(additives, false)
		case shapeClose:
			if len(comparisons) > 1 {
				comparisons = comparisons[:len(comparisons)-1]
				additives = additives[:len(additives)-1]
			}
		case shapeComma:
			comparisons[len(comparisons)-1] = false
			additives[len(additives)-1] = false
		case shapeOperator:
			if !token.unary {
				switch token.text {
				case "+", "-":
					additives[len(additives)-1] = true
				case "<", ">", "<>", "==", ">=", "<=":
					comparisons[len(comparisons)-1] = true
				}
			}
		}
		if comparisons[len(comparisons)-1] && additives[len(additives)-1] {
			return true
		}
	}
	return false
}

// expressionShapeFindings reports the line-level expression checks: A4
// unbalanced parentheses and A10(a) comparisons mixed with unparenthesized
// addition or subtraction. As everywhere in the shipped machinery, lines whose
// quoting is unreliable stay silent, and an unbalanced line is reported once
// instead of also carrying an unreliable grouping warning.
func expressionShapeFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		tokens, balanced := scanShape(line.maskedCode)
		if !balanced {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Error,
				Message: "The parentheses on this line do not balance, so the expression is not evaluated. Close the parentheses.",
			})
			continue
		}
		if mixesComparisonAndAdditive(tokens) {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Warning,
				Message: "PCM groups the comparison and the unparenthesized + or - on this line at one left-to-right level. Add parentheses around the operands.",
			})
		}
	}
	return findings
}
