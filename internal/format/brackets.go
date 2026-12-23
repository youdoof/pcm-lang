package format

import (
	"regexp"
	"strings"

	"pcm-lang/internal/syntax"
)

// bracketGaps lists the gaps around the commas of a call, inside brackets, and
// between a function's name and its (. All of them close up but the one after a
// comma. They come in no particular order.
//
// A gap beside a comma is between two arguments and inside neither, so it is
// neutral even before a sign. Padding is inside the expression the brackets
// hold, so it stays where CALYPSO may read it: before a sign, a logical word or
// a dot, and on both sides of a bare number (see isBareNumber).
func bracketGaps(tokens []syntax.Token) []gap {
	between := func(i int, closes bool) gap {
		return gap{tokenEnd(tokens[i]), tokens[i+1].Pos, closes}
	}
	var gaps []gap
	var open []int // the brackets not closed yet, as indexes in tokens
	for i, tok := range tokens {
		switch tok.Role {
		case syntax.CallCommaRole:
			gaps = append(gaps, between(i-1, true), between(i, false))
		case syntax.CallOpenRole, syntax.GroupOpenRole, syntax.IndexOpenRole:
			if tok.Role == syntax.CallOpenRole && endsPlainName(tokens[:i]) {
				gaps = append(gaps, between(i-1, true))
			}
			open = append(open, i)
		case syntax.CallCloseRole, syntax.GroupCloseRole, syntax.IndexCloseRole:
			start := open[len(open)-1]
			open = open[:len(open)-1]
			content := tokens[start+1 : i]
			if isBareNumber(content) {
				continue
			}
			if len(content) > 0 && !keepsBlankBefore(content[0]) {
				gaps = append(gaps, between(start, true))
			}
			gaps = append(gaps, between(i-1, true))
		}
	}
	return gaps
}

// endsPlainName reports whether the last token is a name on its own: no
// logical word, no attribute after a dot, and nothing that starts with a digit.
func endsPlainName(tokens []syntax.Token) bool {
	last := tokens[len(tokens)-1]
	afterDot := len(tokens) > 1 && tokens[len(tokens)-2].Text == "."
	return last.Role == "" && last.Text[0] != '"' && !startsWithDigit(last.Text) && !isLogicalWord(last.Text) && !afterDot
}

// keepsBlankBefore reports a token where a blank between it and an opening
// bracket may be read as an operand or as part of the token.
func keepsBlankBefore(tok syntax.Token) bool {
	return tok.Role == syntax.SignRole || tok.Text == "." || isLogicalWord(tok.Text)
}

func isLogicalWord(text string) bool {
	switch strings.ToLower(text) {
	case "and", "or", "not":
		return true
	}
	return false
}

var numberSpelling = regexp.MustCompile(`^[-+]?[0-9.]+([eEdD][-+]?[0-9.]+)?$`)

// isBareNumber reports tokens that are one number written with a sign, with a
// signed exponent, or with its decimal point first. CALYPSO may read those as
// one number only when nothing else is in the brackets, not even a blank.
func isBareNumber(tokens []syntax.Token) bool {
	var text strings.Builder
	for _, tok := range tokens {
		text.WriteString(tok.Text)
	}
	number := text.String()
	return numberSpelling.MatchString(number) && (strings.ContainsAny(number, "+-") || number[0] == '.')
}
