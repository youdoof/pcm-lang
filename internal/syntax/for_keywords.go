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
// A keyword written straight against a number, such as the to and the step of
// 1to5step2, is no word of its own. It counts when the split lands on it (see
// landsOnKeyword).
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
	if to, step := ForSplit(header); landsOnTo(header, to) && (step < 0 || landsOnStep(header, to, step)) {
		last := header[to+len("to"):]
		if step >= 0 {
			last = header[step+len("step"):]
		}
		if !oneExpression(lexed(last)) {
			return -1, -1, false
		}
		return to, step, true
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

// landsOnTo reports whether the split's to, at offset to, is a keyword that ends
// the start value.
func landsOnTo(header string, to int) bool {
	if to < 0 {
		return false
	}
	equals := strings.Index(header[:to], "=")
	return equals >= 0 && landsOnKeyword(header[equals+1:], to-equals-1, "to")
}

// landsOnStep reports whether the split's step, at offset step, is a keyword
// that ends the end value, where to is the offset of the split's to.
func landsOnStep(header string, to, step int) bool {
	from := to + len("to")
	return to >= 0 && step >= from && landsOnKeyword(header[from:], step-from, "step")
}

// ForReachesEnd reports whether the split's to is a keyword that ends the start
// value of the header, with text after it.
func ForReachesEnd(header string) bool {
	to, _ := ForSplit(header)
	return landsOnTo(header, to) && strings.TrimSpace(header[to+len("to"):]) != ""
}

// landsOnKeyword reports whether the word at offset at of text is a keyword that
// ends the field text starts with: the text before it is one expression, and no
// letter touches it. A number may, on either side, as in 1to5. In nto5 and 1ton
// the word is part of a name.
func landsOnKeyword(text string, at int, word string) bool {
	if !oneExpression(lexed(text[:at])) {
		return false
	}
	end := at + len(word)
	if end < len(text) && isNameStart(text[end]) {
		return false
	}
	// The name characters right before the word are a number, or none.
	from := at
	for from > 0 && isNameChar(text[from-1]) {
		from--
	}
	return from == at || isWholeNumber(text[from:at])
}

// isWholeNumber reports digits, with an exponent such as the one of 1e5 or none.
func isWholeNumber(run string) bool {
	if at := strings.IndexAny(run, "eEdD"); at >= 0 {
		return isNumericRun(run[:at]) && isNumericRun(run[at+1:])
	}
	return isNumericRun(run)
}

// lexed returns the tokens of text, or none when a quote in it does not close.
func lexed(text string) []token {
	tokens, unterminated := lexLine(text)
	if unterminated {
		return nil
	}
	return tokens
}

// oneExpression reports whether the tokens form one well-formed expression.
func oneExpression(tokens []token) bool {
	if len(tokens) == 0 {
		return false
	}
	expr, _ := parseExpr(tokens)
	return expr != nil
}

// ForSplit returns the byte offsets, in a for header, of the first to and the
// first step anywhere in it, ASCII case folded, with no word boundaries and
// quoted text included; -1 for one the header does not hold.
func ForSplit(header string) (to, step int) {
	return indexFold(header, "to"), indexFold(header, "step")
}

// ForSplitShifted reports whether ForSplit lands anywhere but on the keywords
// the header writes: the ones ForKeywords takes, or, for a header it rejects,
// the first whole word outside quoted text. A keyword glued to a number counts
// too, where the split lands on it. A shifted split takes a to or a step inside
// a name or quoted text, so the fields are not the ones written.
func ForSplitShifted(header string) bool {
	to, step, strict := ForKeywords(header)
	if !strict {
		to, step = wholeWord(header, "to"), wholeWord(header, "step")
	}
	splitTo, splitStep := ForSplit(header)
	return splitTo != to && !landsOnTo(header, splitTo) ||
		splitStep != step && !landsOnStep(header, splitTo, splitStep)
}

// wholeWord returns the byte offset of the first match of the word in text,
// in any case, outside quoted text and with no name character on either side,
// or -1.
func wholeWord(text, word string) int {
	quoted := false
	for i := 0; i+len(word) <= len(text); i++ {
		if text[i] == '"' {
			quoted = !quoted
		}
		end := i + len(word)
		if !quoted && strings.EqualFold(text[i:end], word) &&
			(i == 0 || !isNameChar(text[i-1])) && (end == len(text) || !isNameChar(text[end])) {
			return i
		}
	}
	return -1
}

// indexFold returns the byte offset of the first match of the word in text,
// in any case, or -1.
func indexFold(text, word string) int {
	for i := 0; i+len(word) <= len(text); i++ {
		if strings.EqualFold(text[i:i+len(word)], word) {
			return i
		}
	}
	return -1
}
