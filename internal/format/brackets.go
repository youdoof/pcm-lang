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
// The gap after a comma is outside every argument, so it is neutral even before
// a sign. Padding, and the gap before a comma, touch what the brackets hold, so
// they stay where CALYPSO may read them: before a sign, a logical word or a
// dot, and on both sides of a bare number (see isBareNumber).
func bracketGaps(tokens []syntax.Token) []gap {
	between := func(i int, closes bool) gap {
		return gap{tokenEnd(tokens[i]), tokens[i+1].Pos, closes}
	}
	var gaps []gap
	// starts holds, for each open bracket, the index of the bracket or of the
	// last comma in it: the token right before the content being read.
	var starts []int
	for i, tok := range tokens {
		switch tok.Role {
		case syntax.CallOpenRole, syntax.GroupOpenRole, syntax.IndexOpenRole:
			if tok.Role == syntax.CallOpenRole && endsPlainName(tokens[:i]) {
				gaps = append(gaps, between(i-1, true))
			}
			starts = append(starts, i)
		case syntax.CallCommaRole, syntax.CallCloseRole, syntax.GroupCloseRole, syntax.IndexCloseRole:
			start := starts[len(starts)-1]
			content := tokens[start+1 : i]
			bare := isBareNumber(content)
			if tokens[start].Role != syntax.CallCommaRole && len(content) > 0 && !bare && !keepsBlankBefore(content[0]) {
				gaps = append(gaps, between(start, true))
			}
			if !bare {
				gaps = append(gaps, between(i-1, true))
			}
			if tok.Role == syntax.CallCommaRole {
				gaps = append(gaps, between(i, false))
				starts[len(starts)-1] = i
			} else {
				starts = starts[:len(starts)-1]
			}
		}
	}
	return gaps
}

// endsPlainName reports whether the last token is a name on its own: no
// logical word, no attribute after a dot, and nothing that starts with a digit.
func endsPlainName(tokens []syntax.Token) bool {
	last := tokens[len(tokens)-1]
	afterDot := len(tokens) > 1 && tokens[len(tokens)-2].Text == "."
	return last.Role == "" && last.Text[0] != '"' && !startsWithDigit(last.Text) && !syntax.IsLogicalWord(last.Text) && !afterDot
}

// keepsBlankBefore reports a token where a blank between it and an opening
// bracket may be read as an operand or as part of the token.
func keepsBlankBefore(tok syntax.Token) bool {
	return tok.Role == syntax.SignRole || tok.Text == "." || syntax.IsLogicalWord(tok.Text)
}

var numberSpelling = regexp.MustCompile(`^[-+]?[0-9.]+([eEdD][-+]?[0-9.]+)?$`)

// isBareNumber reports tokens that are one number written with a sign, with a
// signed exponent, or with its decimal point first. CALYPSO may read those as
// one number only when nothing else is in the brackets or the argument, not
// even a blank.
func isBareNumber(tokens []syntax.Token) bool {
	var text strings.Builder
	for _, tok := range tokens {
		text.WriteString(tok.Text)
	}
	number := text.String()
	return numberSpelling.MatchString(number) && (strings.ContainsAny(number, "+-") || number[0] == '.')
}
