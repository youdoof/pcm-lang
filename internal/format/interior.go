package format

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"pcm-lang/internal/syntax"
)

// The notes on a line whose whole interior is left alone.
const (
	keptSpacing    = " The spacing inside it is left as written."
	unreadNote     = "This line cannot be read in full, or a gap in it holds something other than spaces and tabs." + keptSpacing
	openQuoteNote  = "This line ends inside a quote." + keptSpacing + " So is the whitespace at its end."
	digitNote      = "This line starts with a digit, so without its spaces it could become a jump label." + keptSpacing
	tabNote        = "The tab after this %s may stop the line from being a %s." + keptSpacing
	prefixNote     = "CALYPSO may read this line as %[1]s %[2]s line, because it starts with %[2]s." + keptSpacing
	gluedSignsNote = "Two signs follow the = of this line, and with a space before them they could read as one operator." + keptSpacing
	gluedWordNote  = "With a space after it, the %s at the start of this line could become a statement word." + keptSpacing
)

// CALYPSO may read a line as one of these statements by the letters it starts
// with. The first ones count anywhere. The others count only in their own kind
// of block, where they also fail the block check.
var (
	statementPrefixes = []string{"goto", "repeat", "selectCase"}
	blockPrefixes     = []string{"next", "until", "case", "endSelect"}
)

// gap is the whitespace between two neighboring tokens of a line, or between
// the last one and a comment, as byte offsets in the line. It is written as one
// space, or as nothing when it closes.
type gap struct {
	start, end int
	closes     bool
}

// interior returns the neutral gaps between the line's tokens, and the one
// before a glued comment, in order. When the line's whole interior is left
// alone it returns no gap, and the message that says so unless the line needs
// none. paired is the block check's verdict.
func interior(l line, paired bool) (gaps []gap, note string) {
	if !l.indents || l.stmt == nil || l.stmt.Kind == syntax.Case {
		return nil, ""
	}
	if note := leftAlone(l.stmt, paired); note != "" {
		return nil, note
	}
	if !isCommand(l.stmt) && !isHeader(l.stmt) {
		return append(nextGap(l.stmt), commentGap(l)...), ""
	}
	gaps = slices.Concat(operatorGaps(l), headerGaps(l), bracketGaps(l.stmt.Tokens))
	slices.SortFunc(gaps, func(a, b gap) int { return a.start - b.start })
	first := l.stmt.Tokens[0]
	if len(gaps) > 0 && gaps[0] == (gap{start: tokenEnd(first), end: tokenEnd(first)}) && syntax.StartsStatement(first.Text) {
		return nil, fmt.Sprintf(gluedWordNote, first.Text)
	}
	return append(gaps, commentGap(l)...), ""
}

// nextGap returns the gap between a next that closes a loop and its index
// name, or nothing. With no loop open, next is no statement word.
func nextGap(stmt *syntax.Stmt) []gap {
	if stmt.Kind != syntax.Next || stmt.ClosesNothing || len(stmt.Tokens) == 1 {
		return nil
	}
	return []gap{{start: tokenEnd(stmt.Tokens[0]), end: stmt.Tokens[1].Pos}}
}

// commentGap returns the place for a space before a comment glued to the
// line's last token, or nothing. The comment is cut off before the line is
// read, so the space reaches no statement. A gap already there stays as
// written, whatever its width. So does the lack of one on a line that starts
// with a digit, where a blank may decide whether it is a jump label.
func commentGap(l line) []gap {
	end := tokenEnd(l.stmt.Tokens[len(l.stmt.Tokens)-1])
	if !strings.HasPrefix(l.text[end:], "//") || startsWithDigit(l.stmt.Text) {
		return nil
	}
	return []gap{{start: end, end: end}}
}

// leftAlone returns the note on a statement whose whole interior is left
// alone, or "".
func leftAlone(stmt *syntax.Stmt, paired bool) string {
	switch {
	case stmt.Unterminated:
		return openQuoteNote
	case stmt.Kind == syntax.If && strings.HasPrefix(stmt.Text[len("if"):], "\t"):
		return fmt.Sprintf(tabNote, "if", "condition")
	case stmt.Kind == syntax.For && strings.HasPrefix(stmt.Text[len("for"):], "\t"):
		return fmt.Sprintf(tabNote, "for", "loop")
	case !stmt.FullyParsed || slices.ContainsFunc(stmt.Tokens, holdsOddBlank):
		return unreadNote
	case holdsGluedSigns(stmt.Tokens):
		return gluedSignsNote
	case !isCommand(stmt):
		return ""
	case startsWithDigit(stmt.Text):
		return digitNote
	}
	prefixes := statementPrefixes
	if !paired {
		prefixes = slices.Concat(statementPrefixes, blockPrefixes)
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(strings.ToLower(stmt.Text), strings.ToLower(prefix)) {
			return fmt.Sprintf(prefixNote, article(prefix), prefix)
		}
	}
	return ""
}

func article(word string) string {
	if strings.ContainsRune("aeiou", rune(word[0])) {
		return "an"
	}
	return "a"
}

// holdsOddBlank reports a no-break or other wide space outside quotes, which
// the parser takes as part of a name. It looks like a gap and is none.
func holdsOddBlank(tok syntax.Token) bool {
	return !strings.HasPrefix(tok.Text, `"`) && strings.ContainsFunc(tok.Text, unicode.IsSpace)
}

// holdsGluedSigns reports two signs with nothing between them. The parser reads
// them apart only in x=--b, right after the =. With a space there, -- would be
// one unknown operator.
func holdsGluedSigns(tokens []syntax.Token) bool {
	for i, tok := range tokens[1:] {
		if tok.Role == syntax.SignRole && tokens[i].Role == syntax.SignRole && tokenEnd(tokens[i]) == tok.Pos {
			return true
		}
	}
	return false
}

// isCommand reports a line that starts with no statement word.
func isCommand(stmt *syntax.Stmt) bool {
	return stmt.Kind == syntax.Assignment || stmt.Kind == syntax.Expression
}

// isHeader reports a line that holds a condition, a selection's test or the
// fields of a loop.
func isHeader(stmt *syntax.Stmt) bool {
	switch stmt.Kind {
	case syntax.If, syntax.For, syntax.Until, syntax.SelectCase:
		return true
	}
	return false
}

// headerGaps lists the gaps beside the words of a header: after the first
// one, before then, and around to and step.
//
// A then written straight after a name stays there, because the name may be a
// longer one that holds it, such as strengthen. A to or step is split from a
// bracket only. Straight beside anything else it stays there.
func headerGaps(l line) []gap {
	if !isHeader(l.stmt) {
		return nil
	}
	tokens := l.stmt.Tokens
	gaps := []gap{{start: tokenEnd(tokens[0]), end: tokens[1].Pos}}
	for i, tok := range tokens[1:] {
		if tok.Role != syntax.KeywordRole {
			continue
		}
		left := tokens[i]
		before := gap{start: tokenEnd(left), end: tok.Pos}
		if before.start < before.end || closesBracket(left) || l.stmt.Kind == syntax.If && !endsInName(left) {
			gaps = append(gaps, before)
		}
		if l.stmt.Kind != syntax.For {
			continue
		}
		right := tokens[i+2]
		if after := (gap{start: tokenEnd(tok), end: right.Pos}); after.start < after.end || right.Text == "(" {
			gaps = append(gaps, after)
		}
	}
	return gaps
}

// keepsGapsAroundAssignment reports whether the gaps around the = of a for
// header stay as written, where after is the tokens after that =. They stay
// where a blank before the start value may be read as an operand of its own, or
// stop the value being a number: before a sign, a not, a number such as .5, and
// a value that is one number with a signed exponent.
func keepsGapsAroundAssignment(after []syntax.Token) bool {
	toWord := slices.IndexFunc(after, func(tok syntax.Token) bool { return tok.Role == syntax.KeywordRole })
	start := after[:toWord]
	first := start[0]
	if first.Role == syntax.SignRole || first.Role == syntax.NotRole || first.Text == "." {
		return true
	}
	// 1e-5 and 1e -5 are three tokens: digits with an e, the sign and digits.
	return len(start) == 3 && (start[1].Role == syntax.ExponentSignRole || mayBeExponent(first, start[1]))
}

// endsInName reports a name, or a digit-led one such as 5foo. A number, a
// quote and a bracket are none.
func endsInName(tok syntax.Token) bool {
	return !strings.HasSuffix(tok.Text, `"`) && !closesBracket(tok) && !numberSpelling.MatchString(tok.Text)
}

func closesBracket(tok syntax.Token) bool { return tok.Text == ")" || tok.Text == "]" }

// operatorGaps lists the gaps around the = of an assignment, and around each
// operator, and and or included, between two operands.
//
// A gap inside an expression beside a sign or not is not neutral, because
// CALYPSO may read the blank as an operand. An operator right before a sign,
// or before a number such as .5, keeps both its gaps.
func operatorGaps(l line) []gap {
	var gaps []gap
	tokens := l.stmt.Tokens
	for i, tok := range tokens {
		assigns, word := tok.Role == syntax.AssignmentRole, tok.Role == syntax.LogicalWordRole
		if !assigns && !word && tok.Role != syntax.OperatorRole {
			continue
		}
		left, right := tokens[i-1], tokens[i+1]
		before, after := gap{start: tokenEnd(left), end: tok.Pos}, gap{start: tokenEnd(tok), end: right.Pos}
		switch {
		case assigns && l.stmt.Kind == syntax.For && keepsGapsAroundAssignment(tokens[i+1:]):
		case assigns:
			gaps = append(gaps, before, after)
		case right.Role == syntax.SignRole || right.Text == "." || mayBeExponent(left, tok):
		case word && !(isSpaces(l.text[before.start:before.end]) && isSpaces(l.text[after.start:after.end])):
			// CALYPSO may not read the word as an operator beside a tab or
			// glued to its left.
		case right.Role == syntax.NotRole:
			gaps = append(gaps, before)
		default:
			gaps = append(gaps, before, after)
		}
	}
	return gaps
}

func tokenEnd(tok syntax.Token) int { return tok.Pos + len(tok.Text) }

// isSpaces reports whether text is one or more spaces.
func isSpaces(text string) bool { return text != "" && strings.Trim(text, " ") == "" }

// mayBeExponent reports a + or - after digits that end in an exponent letter,
// as in 1e -5, where it may be the sign of that exponent. The number 1e5 has
// its whole exponent.
func mayBeExponent(left, operator syntax.Token) bool {
	digits := strings.TrimRight(left.Text, "eEdD")
	return (operator.Text == "-" || operator.Text == "+") && digits != "" && len(digits) == len(left.Text)-1 &&
		strings.Trim(digits, "0123456789.") == ""
}

func startsWithDigit(text string) bool { return text[0] >= '0' && text[0] <= '9' }

// spaceGaps writes one space in each of the gaps, or nothing in one that closes.
func spaceGaps(text string, gaps []gap) string {
	for _, g := range slices.Backward(gaps) {
		space := " "
		if g.closes {
			space = ""
		}
		text = text[:g.start] + space + text[g.end:]
	}
	return text
}
