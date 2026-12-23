package syntax

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// CasePartKind names the three shapes a case match part takes.
type CasePartKind string

const (
	CaseValue CasePartKind = "value" // an exact value, matched with ==
	CaseRange CasePartKind = "range" // lo to hi
	CaseIs    CasePartKind = "is"    // is <comparison operator> tail
)

// CasePart is one match part of a case line, split the way the selection
// rebuilds it into a comparison (docs/grammar.md, selectCase): a range
// when the part's first to, in any case, has a non-letter on each side and
// text on both; otherwise an is comparison when the part holds the word
// is, in any case; otherwise an exact value. Quoted text is not skipped,
// so a to or is written inside quotes splits the part as well.
//
// Value holds an exact value's tree, or an is part's rebuilt comparison:
// a binary node whose left operand is the CaseTestExpr placeholder and
// whose operator and right operand come from the text after is, grouped
// by the flat tier as written, so `is > n - 1` is ((test) > n) - 1. Lo
// and Hi hold a range's bounds. A tree is nil when its text is not one
// well-formed expression; an is part also fails when is does not lead the
// part, appears twice, or is not followed by a comparison operator.
type CasePart struct {
	Text   string
	Kind   CasePartKind
	Value  *Expr
	Lo, Hi *Expr
}

// Parsed reports whether every tree the part's kind needs was built.
func (c CasePart) Parsed() bool {
	if c.Kind == CaseRange {
		return c.Lo != nil && c.Hi != nil
	}
	return c.Value != nil
}

// Exprs returns the part's trees in written order.
func (c CasePart) Exprs() []*Expr {
	if c.Kind == CaseRange {
		return []*Expr{c.Lo, c.Hi}
	}
	return []*Expr{c.Value}
}

// parseCasePart splits and parses one trimmed match part.
func (stmt *Stmt) parseCasePart(match slot) CasePart {
	text := match.text
	lower := strings.ToLower(text)
	if at := strings.Index(lower, "to"); at > 0 && at+2 < len(text) &&
		!letterBefore(text, at) && !letterAt(text, at+2) {
		stmt.addTokens(match.keyword(at, "to"))
		return CasePart{Text: text, Kind: CaseRange,
			Lo: stmt.parseSlot(match.part(0, at)), Hi: stmt.parseSlot(match.part(at+2, len(text)))}
	}
	words := wordOffsets(lower, "is")
	if len(words) == 0 {
		return CasePart{Text: text, Kind: CaseValue, Value: stmt.parseSlot(match)}
	}
	part := CasePart{Text: text, Kind: CaseIs}
	if words[0] == 0 && len(words) == 1 {
		stmt.addTokens(match.token(0, 2, KeywordRole))
		part.Value = stmt.parseIsComparison(match.part(2, len(text)))
	}
	return part
}

// parseIsComparison parses the text after is as the comparison the
// selection rebuilds, with the test as its left operand.
func (stmt *Stmt) parseIsComparison(tail slot) *Expr {
	tokens, unterminated := tail.lex()
	if unterminated || len(tokens) == 0 || tokens[0].kind != tkOp {
		return nil
	}
	switch tokens[0].text {
	case "<", ">", "==", "<>", ">=", "<=":
	default:
		return nil
	}
	tokens = append([]token{{kind: tkCaseTest}}, tokens...)
	expr, _ := parseExpr(tokens)
	stmt.addTokens(tokens[1:]...)
	return expr
}

// wordOffsets returns every offset of word in lower that has a non-letter,
// or the text's edge, on each side.
func wordOffsets(lower, word string) []int {
	var offsets []int
	for from := 0; ; {
		at := strings.Index(lower[from:], word)
		if at < 0 {
			return offsets
		}
		at += from
		if !letterBefore(lower, at) && !letterAt(lower, at+len(word)) {
			offsets = append(offsets, at)
		}
		from = at + len(word)
	}
}

func letterBefore(text string, at int) bool {
	if at == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(text[:at])
	return unicode.IsLetter(r)
}

func letterAt(text string, at int) bool {
	if at >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[at:])
	return unicode.IsLetter(r)
}
