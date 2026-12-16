package syntax

import "strings"

// ForKeywords returns the byte offsets, in a for header (the text after the
// for keyword), of the to and the step the header writes: the keywords a
// strict reading of the documented form for index = start to end
// [step increment] takes. The strict reading is an index name, a lone =,
// then the start, end and increment, each one expression under the shared
// expression parser. Its to is the first to word, in any case, that ends a
// start expression; its step is the first step word that ends an end
// expression. step is -1 when the header writes none, and ok is false when
// the header does not read that way.
//
// The split cuts a header at the first to and step anywhere in it (see
// ForFault); comparing those offsets with these says whether the cut lands
// on the keywords as written (Linter-only).
func ForKeywords(header string) (to, step int, ok bool) {
	tokens, unterminated := lexLine(header)
	if unterminated || len(tokens) < 3 || !validTargetName(tokens[0]) ||
		tokens[1].kind != tkOp || tokens[1].text != "=" {
		return -1, -1, false
	}
	at := keywordEnding(tokens, 2, "to")
	if at < 0 {
		return -1, -1, false
	}
	stepAt := keywordEnding(tokens, at+1, "step")
	rest := at + 1
	if stepAt >= 0 {
		rest = stepAt + 1
	}
	if !oneExpression(tokens[rest:]) {
		return -1, -1, false
	}
	step = -1
	if stepAt >= 0 {
		step = tokens[stepAt].pos
	}
	return tokens[at].pos, step, true
}

// keywordEnding returns the index of the first token after from that is the
// word, in any case, with the tokens from from up to it forming one
// expression; -1 when there is none.
func keywordEnding(tokens []token, from int, word string) int {
	for k := from + 1; k < len(tokens); k++ {
		if tokens[k].kind == tkName && strings.EqualFold(tokens[k].text, word) && oneExpression(tokens[from:k]) {
			return k
		}
	}
	return -1
}

// oneExpression reports whether the tokens form one well-formed expression.
func oneExpression(tokens []token) bool {
	if len(tokens) == 0 {
		return false
	}
	expr, _ := parseExpr(tokens)
	return expr != nil
}
