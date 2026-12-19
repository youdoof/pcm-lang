package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The quoted-bracket checks (docs/grammar.md, quirks 46 and 91). The linter
// reads quoted text as one token, so a ( ) [ or ] inside it never opens or
// closes a group. A group whose quoted text holds a character of the
// group's own kind therefore balances only when quoted characters are
// skipped; counted with them, the group closes at another place or not at
// all. A quoted bracket of the other kind leaves the count alone, and so do
// literals whose characters pair among themselves, such as "(a)" or the two
// literals in f("(", ")").
//
// The two checks split that shape by where the count ends. A parenthesis
// group that the count never closes, as in len("a(b"), is quirk 91's error:
// the reference counts quoted characters, and such a call gave no value in
// a run. Every other shape is quirk 46's warning: a group the count closes
// early, as in len("a)") or len(")("), whose call still read its text in a
// run, and every square-bracket group, which no run has shown.

const quotedBracketMessage = "The quoted text %s holds a %c that leaves the %s around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = %s, and use the parameter inside the %s."

const quotedOpenParenthesisMessage = "The quoted text %s holds a ( that the parentheses around it never close when quoted characters are counted, so the group gives no value. Put the text in a parameter on its own line, as in text = %s, and use the parameter inside the parentheses."

// firstQuotedBrackets returns, as the findings' messages, the first
// parenthesis group in text that the count with quoted characters never
// closes (quirk 91), and the first other group whose quoted text
// unbalances it (quirk 46). Either may be empty.
func firstQuotedBrackets(text string) (openMessage, bracketMessage string) {
	masked, ok := maskStrings(text)
	if !ok {
		return "", ""
	}
	spans := quotedSpans(text)
	// A group nested in a flagged group of its own kind inherits that
	// group's miscount, so it is skipped up to the flagged group's written
	// closer. A group of the other kind counts on its own.
	skipTo := map[byte]int{}
	for i := 0; i < len(masked); i++ {
		open, close, pair := masked[i], byte(')'), "parentheses"
		switch open {
		case '(':
		case '[':
			close, pair = ']', "brackets"
		default:
			continue
		}
		if i < skipTo[open] {
			continue
		}
		written := closerFrom(masked, i, open, close)
		if written < 0 {
			// An unclosed group keeps quirk 29's error.
			continue
		}
		counted := closerFrom(text, i, open, close)
		if counted == written {
			continue
		}
		// The counts differ only because a literal in the group holds an
		// unpaired character of its kind, so the helpers always name one.
		skipTo[open] = written
		literals := spansWithin(spans, i, written)
		if open == '(' && counted < 0 {
			if openMessage == "" {
				literal := firstOpenLiteral(text, literals)
				openMessage = fmt.Sprintf(quotedOpenParenthesisMessage, literal, literal)
			}
			continue
		}
		if bracketMessage == "" {
			literal, char := firstUnpairedLiteral(text, literals, open, close)
			bracketMessage = fmt.Sprintf(quotedBracketMessage, literal, char, pair, literal, pair)
		}
	}
	return openMessage, bracketMessage
}

// spansWithin returns the spans that lie between from and to.
func spansWithin(spans [][2]int, from, to int) [][2]int {
	var within [][2]int
	for _, span := range spans {
		if span[0] >= from && span[1] <= to {
			within = append(within, span)
		}
	}
	return within
}

// firstOpenLiteral returns the first of the spans' literals that holds a
// ( with no ) after it inside the same literal, or else the last one.
func firstOpenLiteral(text string, spans [][2]int) string {
	literal := ""
	for _, span := range spans {
		literal = text[span[0] : span[1]+1]
		depth := 0
		for j := span[0]; j <= span[1]; j++ {
			switch {
			case text[j] == '(':
				depth++
			case text[j] == ')' && depth > 0:
				depth--
			}
		}
		if depth > 0 {
			break
		}
	}
	return literal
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

// firstUnpairedLiteral returns the first of the spans' literals whose own
// open and close characters do not pair, or else the last one, and the
// character to name: a close character that comes before its partner, or
// else a surplus open.
func firstUnpairedLiteral(text string, spans [][2]int, open, close byte) (string, byte) {
	literal, char := "", close
	for _, span := range spans {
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
		literal = text[span[0] : span[1]+1]
		if early {
			break
		}
		if balance > 0 {
			char = open
			break
		}
	}
	return literal, char
}

// quotedBracketStmtFindings reports quirks 91 and 46 for one statement,
// each at most once: the first group its expression slots hold that
// carries each shape. The slots are the ones quirk 44 reads. A line the
// first-= split reads as something else keeps quirk 42's finding alone,
// and an elseif line keeps quirk 3's.
func quotedBracketStmtFindings(stmt *syntax.Stmt) []Finding {
	if stmt.Unterminated || stringIndexFired(stmt) {
		// A quoted index keeps quirk 34's error alone: writing the index
		// as a number removes the quoted bracket too.
		return nil
	}
	var texts []string
	switch stmt.Kind {
	case syntax.Assignment, syntax.Expression:
		if stmt.Split != syntax.SplitPlain || isElseifLine(stmt) {
			return nil
		}
		// A plain line's target holds no quote or (, so the whole line
		// reads the same groups as its index and value.
		texts = []string{stmt.Text}
	case syntax.If, syntax.Until, syntax.SelectCase:
		texts = []string{stmt.Condition}
	case syntax.For:
		if forHeaderShifted(stmt) {
			return nil // quirk 5's alone
		}
		texts = []string{stmt.Start, stmt.End, stmt.Step}
	case syntax.Case:
		texts = stmt.Matches
	}
	var openMessage, bracketMessage string
	for _, text := range texts {
		open, bracket := firstQuotedBrackets(text)
		if openMessage == "" {
			openMessage = open
		}
		if bracketMessage == "" {
			bracketMessage = bracket
		}
	}
	var findings []Finding
	if openMessage != "" {
		findings = append(findings, Finding{stmt.Line, Error, openMessage, CheckQuotedOpenParenthesis})
	}
	if bracketMessage != "" {
		findings = append(findings, Finding{stmt.Line, Warning, bracketMessage, CheckQuotedBracketInGroup})
	}
	return findings
}

// quotedBracketFindings reports quirks 91 and 46 over every statement.
func quotedBracketFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		findings = append(findings, quotedBracketStmtFindings(stmt)...)
	})
	return findings
}
