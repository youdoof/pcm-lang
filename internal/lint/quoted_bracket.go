package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The quoted-bracket check (docs/grammar.md, quirk 46). The linter reads
// quoted text as one token, so a ( ) [ or ] inside it never opens or closes
// a group. A group whose quoted text holds a character of the group's own
// kind therefore balances only when quoted characters are skipped; counted
// with them, the group closes at another place or not at all. The check
// reports that shape: the written group closes, and counting the group's
// own kind of character, quoted text included, does not close it there. A
// quoted bracket of the other kind leaves the count alone, and so do
// literals whose characters pair among themselves, such as "(a)" or the
// two literals in f("(", ")").
//
// The message makes no runtime claim: how CALYPSO reads such a line stays
// guide prose (observed for parentheses on build 7.2.20; a quoted square
// bracket inside square brackets is unverified).

const quotedBracketMessage = "The quoted text %s holds a %c that leaves the %s around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = %s, and use the parameter inside the %s."

// firstQuotedBracket returns the first group in text whose quoted text
// unbalances it, as the finding's message.
func firstQuotedBracket(text string) (string, bool) {
	masked, ok := maskStrings(text)
	if !ok {
		return "", false
	}
	spans := quotedSpans(text)
	for i := 0; i < len(masked); i++ {
		open, close, pair := masked[i], byte(')'), "parentheses"
		switch open {
		case '(':
		case '[':
			close, pair = ']', "brackets"
		default:
			continue
		}
		written := closerFrom(masked, i, open, close)
		if written < 0 {
			// An unclosed group keeps quirk 29's error.
			continue
		}
		literal, char, found := firstUnpairedLiteral(text, spans, i, written, open, close)
		if !found || closerFrom(text, i, open, close) == written {
			continue
		}
		return fmt.Sprintf(quotedBracketMessage, literal, char, pair, literal, pair), true
	}
	return "", false
}

// closerFrom returns the position of the close character that pairs with
// the open character at i, counting only that kind, or -1.
func closerFrom(text string, i int, open, close byte) int {
	depth := 0
	for j := i; j < len(text); j++ {
		switch text[j] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// quotedSpans returns each quoted literal's first and last position, its
// quotes included, by the lexer's rule: a doubled quote inside a literal
// stays in it. The text's quotes close.
func quotedSpans(text string) [][2]int {
	var spans [][2]int
	start := -1
	for i := 0; i < len(text); i++ {
		if text[i] != '"' {
			continue
		}
		switch {
		case start < 0:
			start = i
		case i+1 < len(text) && text[i+1] == '"':
			i++
		default:
			spans = append(spans, [2]int{start, i})
			start = -1
		}
	}
	return spans
}

// firstUnpairedLiteral returns the first literal between from and to whose
// own open and close characters do not pair, and the character to name: a
// close character that comes before its partner, or else a surplus open.
func firstUnpairedLiteral(text string, spans [][2]int, from, to int, open, close byte) (string, byte, bool) {
	for _, span := range spans {
		if span[0] < from || span[1] > to {
			continue
		}
		balance, early := 0, false
		for j := span[0]; j <= span[1]; j++ {
			switch text[j] {
			case open:
				balance++
			case close:
				balance--
				early = early || balance < 0
			}
		}
		literal := text[span[0] : span[1]+1]
		if early {
			return literal, close, true
		}
		if balance > 0 {
			return literal, open, true
		}
	}
	return "", 0, false
}

// quotedBracketFinding reports quirk 46 for one statement, at most once:
// the first group its expression slots hold whose quoted text unbalances
// it. The slots are the ones quirk 44 reads. A line the first-= split
// reads as something else keeps quirk 42's finding alone, and an elseif
// line keeps quirk 3's.
func quotedBracketFinding(stmt *syntax.Stmt) (Finding, bool) {
	if stmt.Unterminated || stringIndexFired(stmt) {
		// A quoted index keeps quirk 34's error alone: writing the index
		// as a number removes the quoted bracket too.
		return Finding{}, false
	}
	var texts []string
	switch stmt.Kind {
	case syntax.Assignment, syntax.Expression:
		if stmt.Split != syntax.SplitPlain || isElseifLine(stmt) {
			return Finding{}, false
		}
		// A plain line's target holds no quote or (, so the whole line
		// reads the same groups as its index and value.
		texts = []string{stmt.Text}
	case syntax.If, syntax.Until, syntax.SelectCase:
		texts = []string{stmt.Condition}
	case syntax.For:
		if forHeaderShifted(stmt) {
			return Finding{}, false // quirk 5's alone
		}
		texts = []string{stmt.Start, stmt.End, stmt.Step}
	case syntax.Case:
		texts = stmt.Matches
	}
	for _, text := range texts {
		if message, found := firstQuotedBracket(text); found {
			return Finding{stmt.Line, Warning, message, CheckQuotedBracketInGroup}, true
		}
	}
	return Finding{}, false
}

// quotedBracketFindings reports quirk 46 over every statement.
func quotedBracketFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if finding, ok := quotedBracketFinding(stmt); ok {
			findings = append(findings, finding)
		}
	})
	return findings
}
