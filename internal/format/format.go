// Package format changes the whitespace of a PCM script, and only where that
// changes nothing about what the script does: at a neutral gap (see
// docs/adr/0006-the-formatter-changes-only-neutral-gaps.md).
package format

import (
	"strings"

	"pcm-lang/internal/syntax"
)

// Note tells the user about text the formatter left as written.
type Note struct {
	Line    int
	Message string
}

const bareLineFeedNote = "A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends."

// Format returns the formatted script and the notes on what it left alone.
// Before it returns, it checks its own output against the neutral-gap
// guarantee. A failed check gives a *GuaranteeError and no text.
func Format(script string) (string, []Note, error) {
	return formatWith(script, layout)
}

// formatWith is Format with the layout step passed in, so a test can show
// that the guarantee catches a broken one.
func formatWith(script string, layout func(string) string) (string, []Note, error) {
	out := layout(script)
	if line := firstBreach(script, out); line != 0 {
		return "", nil, &GuaranteeError{line}
	}
	if again := layout(out); again != out {
		return "", nil, &GuaranteeError{firstDifferentLine(out, again)}
	}
	return out, notes(script), nil
}

// layout rewrites every neutral gap in the formatter's style.
func layout(script string) string {
	var out strings.Builder
	for _, l := range splitLines(script) {
		if l.trims {
			out.WriteString(strings.TrimRight(l.text, " \t"))
		} else {
			out.WriteString(l.text)
		}
		out.WriteString(l.end)
	}
	return out.String()
}

func notes(script string) []Note {
	for i, l := range splitLines(script) {
		if l.end == "\n" {
			return []Note{{i + 1, bareLineFeedNote}}
		}
	}
	return nil
}

// line is one physical line, numbered as syntax.Lines numbers them.
type line struct {
	text string
	end  string // "\r\n", "\r", "\n" (a bare line feed), or "" at the end of the file
	// trims reports that the whitespace at the end of the line is a neutral
	// gap. It is not beside a bare line feed, which ends no line, or on a line
	// with an unclosed quote, where it may be the author's text.
	trims bool
}

func splitLines(script string) []line {
	unclosed := unclosedQuotes(script)
	texts := syntax.Lines(script)
	lines := make([]line, len(texts))
	at := 0
	afterBareFeed := false
	for i, text := range texts {
		at += len(text)
		end := lineEnd(script[at:])
		at += len(end)
		bareFeed := end == "\n"
		lines[i] = line{text: text, end: end, trims: !bareFeed && !afterBareFeed && !unclosed[i+1]}
		afterBareFeed = bareFeed
	}
	return lines
}

// lineEnd returns the line end that rest starts with, or "" when rest is
// empty.
func lineEnd(rest string) string {
	if strings.HasPrefix(rest, "\r\n") {
		return "\r\n"
	}
	return rest[:min(1, len(rest))]
}

// unclosedQuotes returns the numbers of the lines that end inside a quote.
func unclosedQuotes(script string) map[int]bool {
	lines := map[int]bool{}
	var walk func(stmts []*syntax.Stmt)
	walk = func(stmts []*syntax.Stmt) {
		for _, stmt := range stmts {
			if stmt.Unterminated {
				lines[stmt.Line] = true
			}
			walk(stmt.Body)
			walk(stmt.ElseBody)
		}
	}
	tree, _ := syntax.Parse(script)
	walk(tree.Stmts)
	return lines
}
