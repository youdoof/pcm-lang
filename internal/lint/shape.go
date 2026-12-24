package lint

import (
	"regexp"
	"strings"
)

// Line-level shape checks on expressions. A shape check recognizes the literal
// form of a line — tokens, signs, and grouping structure — without evaluating
// values (see GLOSSARY.md, "shape check"). The scan below records the
// parenthesis group each token of a line's masked code sits in. The
// tree-evaluating checks live in expression_shape.go; this scan is their
// machinery for the lines whose expressions the parser does not carry as
// tree nodes yet (conditions, headers, degraded command lines), and the
// condition check's own input.

type shapeKind int

// unbalancedParenthesesMessage states the defect and the fix. The runtime
// outcome of the unclosed form is not supported by the manual or an observed
// build, so the message makes no runtime claim; the guide carries the
// unverified prose instead (docs/lint.md, "Unbalanced parentheses"). The
// bracket groups count like the parenthesis groups (docs/grammar.md,
// quirk 29).
const unbalancedParenthesesMessage = "A closing parenthesis or bracket is missing on this line. Add it where the expression ends."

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
	return pcmKeywords[strings.ToLower(name)]
}

// pcmKeywords is isPCMKeyword's list, in lower case. A test compares it with
// docs/reference/keywords.md.
//
// PCM keyword spellings live in three lists that answer different questions
// and deliberately differ:
//
//   - this list: every word allowed inside an expression, including the
//     expression-only words then, elseif, to, step, and, or, and not;
//   - statementKeywords in assignments.go: the words that lead a statement
//     line, so a two-name target starting with one is a statement head, not
//     two names — a subset of this list;
//   - the blockKind opener and closer words matched line-initially by
//     blockBoundary in boundaries.go: the subset of statementKeywords that
//     opens or closes a recognized block.
var pcmKeywords = map[string]bool{
	"if": true, "then": true, "else": true, "elseif": true, "endif": true,
	"for": true, "to": true, "step": true, "next": true,
	"repeat": true, "until": true,
	"selectcase": true, "case": true, "caseelse": true, "endselect": true,
	"goto": true, "and": true, "or": true, "not": true,
}

// builtInValues holds the names that read as a value when no parameter has
// them, in lower case. A test compares it with docs/reference/keywords.md.
var builtInValues = map[string]bool{"true": true, "false": true, "pi": true}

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
// the line's parenthesis state: how many `(` groups remain open at the end
// of the line, and whether the parentheses close cleanly in both directions.
// A `)` that closes nothing leaves nothing unclosed, so it does not count
// toward unclosed, but it still makes the line unbalanced. Unrecognized
// bytes, such as the quote characters masking leaves behind, are skipped.
// shapeScan is one line's scan result: the tokens recognized in its masked
// code, how many `(` and `[` groups remain open at the end of the line, and
// whether the groups close cleanly in both directions. The results are
// computed by one pass and always travel together. The bracket groups count
// like the parenthesis groups (docs/grammar.md, quirk 29: an unclosed `[`
// is the same rule), so a line that ends inside either kind is unbalanced.
type shapeScan struct {
	tokens        []shapeToken
	unclosed      int
	unclosedIndex int
	balanced      bool
}

func scanShape(masked string) shapeScan {
	scan := shapeScan{balanced: true}
	level := 0
	indexLevel := 0
	for i := 0; i < len(masked); {
		switch masked[i] {
		case '(':
			scan.tokens = append(scan.tokens, shapeToken{kind: shapeOpen, text: "(", level: level})
			level++
			i++
			continue
		case ')':
			if level == 0 {
				scan.balanced = false
			} else {
				level--
			}
			scan.tokens = append(scan.tokens, shapeToken{kind: shapeClose, text: ")", level: level})
			i++
			continue
		case '[':
			scan.tokens = append(scan.tokens, shapeToken{kind: shapeIndexOpen, text: "[", level: level})
			indexLevel++
			i++
			continue
		case ']':
			if indexLevel == 0 {
				scan.balanced = false
			} else {
				indexLevel--
			}
			scan.tokens = append(scan.tokens, shapeToken{kind: shapeIndexClose, text: "]", level: level})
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
			token.unary = !endsOperand(scan.tokens)
		}
		scan.tokens = append(scan.tokens, token)
		i += len(token.text)
	}
	scan.unclosed = level
	scan.unclosedIndex = indexLevel
	if level != 0 || indexLevel != 0 {
		scan.balanced = false
	}
	return scan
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

// mixesLogicalOperators reports whether and and or share one parenthesis
// group between commas. The documented precedence gives the two operators
// the same weight, so that shape groups left to right; inner parentheses or
// a comma boundary make the grouping explicit and stay quiet.
func mixesLogicalOperators(tokens []shapeToken) bool {
	ands := make([]bool, 1)
	ors := make([]bool, 1)
	for _, token := range tokens {
		switch token.kind {
		case shapeOpen:
			ands = append(ands, false)
			ors = append(ors, false)
		case shapeClose:
			if len(ands) > 1 {
				ands = ands[:len(ands)-1]
				ors = ors[:len(ors)-1]
			}
		case shapeComma:
			ands[len(ands)-1] = false
			ors[len(ors)-1] = false
		case shapeOperator:
			if strings.EqualFold(token.text, "and") {
				ands[len(ands)-1] = true
			} else if strings.EqualFold(token.text, "or") {
				ors[len(ors)-1] = true
			}
		}
		if ands[len(ands)-1] && ors[len(ors)-1] {
			return true
		}
	}
	return false
}

// chainsPower reports whether two ** operators at one parenthesis level are
// separated only by operands — the chain the documented left-associative
// grouping evaluates as (2**3)**2. A binary operator between the powers,
// inner parentheses, or a comma boundary keeps the powers separate
// expressions and stays quiet.
func chainsPower(tokens []shapeToken) bool {
	type powerLevel struct {
		sawPower bool
		blocked  bool // a binary operator at this level separated the powers
	}
	levels := make([]powerLevel, 1)
	for _, token := range tokens {
		switch token.kind {
		case shapeOpen:
			levels = append(levels, powerLevel{})
		case shapeClose:
			if len(levels) > 1 {
				levels = levels[:len(levels)-1]
			}
		case shapeComma:
			levels[len(levels)-1] = powerLevel{}
		case shapeOperator:
			current := &levels[len(levels)-1]
			if token.text == "**" {
				if current.sawPower && !current.blocked {
					return true
				}
				// The chain continues through the power operator itself.
				current.sawPower = true
				current.blocked = false
			} else if !token.unary {
				current.blocked = true
			}
		}
	}
	return false
}

// expressionToken matches one token of the masked line scan: a name, a
// literal (quoted text or a number, with an optional exponent), or an
// operator or punctuation mark.
var expressionToken = regexp.MustCompile(`^(?:` +
	`([\pL_][\pL\pN_]*)|` + // name
	`("(?:[^"]|"")*"|(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eEdD]-?[0-9]+)?)|` + // literal
	`\*\*|<>|<=|>=|==|[-+*/=<>(),\[\]])`)

func isComparisonOperator(token string) bool {
	switch token {
	case "<", ">", "<>", "==", ">=", "<=":
		return true
	}
	return false
}
