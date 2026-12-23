// Package format changes the whitespace of a PCM script, and only where that
// changes nothing about what the script does: at a neutral gap (see
// docs/adr/0006-the-formatter-changes-only-neutral-gaps.md).
package format

import (
	"slices"
	"strings"

	"pcm-lang/internal/syntax"
)

// Note tells the user about text the formatter left as written.
type Note struct {
	Line    int
	Message string
}

// gapBytes are the only characters a neutral gap holds.
const gapBytes = " \t"

const bareLineFeedNote = "A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends."

// DefaultIndent is the number of spaces pcm-fmt indents each block by.
const DefaultIndent = 4

// Format returns the formatted script, each block indented by indent spaces,
// and the notes on what it left alone.
// Before it returns, it checks its own output against the neutral-gap
// guarantee. A failed check gives a *GuaranteeError and no text.
func Format(script string, indent int) (string, []Note, error) {
	return formatWith(script, func(script string) string { return layout(script, indent) })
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
func layout(script string, indent int) string {
	lines := splitLines(script)
	blocks := checkBlocks(script, lines)
	var out strings.Builder
	for i, l := range lines {
		gaps, _ := interior(l, blocks.fault == nil)
		text := spaceGaps(l.text, gaps)
		if l.trims {
			text = strings.TrimRight(text, gapBytes)
		}
		if l.indents && blocks.fault == nil && blocks.levels[i] != keepIndent {
			text = strings.Repeat(" ", indent*blocks.levels[i]) + strings.TrimLeft(text, gapBytes)
		}
		out.WriteString(text)
		out.WriteString(l.end)
	}
	return out.String()
}

// notes returns the notes on a script in line order.
func notes(script string) []Note {
	lines := splitLines(script)
	var notes []Note
	for i, l := range lines {
		if l.end == "\n" {
			notes = append(notes, Note{i + 1, bareLineFeedNote})
			break
		}
	}
	fault := checkBlocks(script, lines).fault
	if fault != nil {
		notes = append(notes, *fault)
	}
	for i, l := range lines {
		if _, note := interior(l, fault == nil); note != "" {
			notes = append(notes, Note{i + 1, note})
		}
	}
	slices.SortStableFunc(notes, func(a, b Note) int { return a.Line - b.Line })
	return notes
}

// line is one physical line, numbered as syntax.Lines numbers them.
type line struct {
	text string
	end  string       // "\r\n", "\r", "\n" (a bare line feed), or "" at the end of the file
	stmt *syntax.Stmt // nil on a blank or comment-only line
	// indents reports that the whitespace at the start of the line is a
	// neutral gap. It is not beside a bare line feed, which ends no line.
	indents bool
	// trims reports the same of the whitespace at the end of the line. It is
	// not on a line with an unclosed quote either, where it may be the author's
	// text.
	trims bool
}

func splitLines(script string) []line {
	stmts := statements(script)
	texts := syntax.Lines(script)
	lines := make([]line, len(texts))
	at := 0
	afterBareFeed := false
	for i, text := range texts {
		at += len(text)
		end := lineEnd(script[at:])
		at += len(end)
		bareFeed := end == "\n"
		indents := !bareFeed && !afterBareFeed
		stmt := stmts[i+1]
		unclosed := stmt != nil && stmt.Unterminated
		lines[i] = line{text: text, end: end, stmt: stmt, indents: indents, trims: indents && !unclosed}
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

// statements returns the script's statements by line number.
func statements(script string) map[int]*syntax.Stmt {
	byLine := map[int]*syntax.Stmt{}
	var walk func(stmts []*syntax.Stmt)
	walk = func(stmts []*syntax.Stmt) {
		for _, stmt := range stmts {
			byLine[stmt.Line] = stmt
			walk(stmt.Body)
			walk(stmt.ElseBody)
		}
	}
	tree, _ := syntax.Parse(script)
	walk(tree.Stmts)
	return byLine
}
