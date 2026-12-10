package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// coverageNotes reports what the parser recognized so a silent run can be
// told apart from a run that found nothing. The notes follow the file's
// findings and any advisory notes, in a fixed order: lines read and
// skipped, blocks paired by kind, blocks dropped as uncertain, and — on a
// non-empty file where nothing was recognized — a marker saying so. Every
// count derives from the parsed tree and the tree-sourced block walk: the
// lines the parse produced statements for and the quoting state it recorded
// per line, the blocks that walk paired and discarded, and the per-line
// recognition the parser recorded — nothing re-derives them from the
// preprocessed lines.
func coverageNotes(tree *syntax.Tree, blocks []block, dropped int) []string {
	read, skipped := countLines(tree)
	notes := []string{
		fmt.Sprintf("Coverage: read %d %s; skipped %d with unclosed quoting.",
			read, plural(read, "line"), skipped),
	}
	if read == 0 {
		return notes
	}
	var ifCount, forCount, repeatCount, selectCount int
	for _, block := range blocks {
		if block.closing.number == 0 {
			continue
		}
		switch block.kind {
		case ifBlock:
			ifCount++
		case forBlock:
			forCount++
		case repeatBlock:
			repeatCount++
		case selectBlock:
			selectCount++
		}
	}
	notes = append(notes, fmt.Sprintf("Coverage: paired %d if, %d for, %d repeat, %d selectCase blocks.",
		ifCount, forCount, repeatCount, selectCount))
	if dropped > 0 {
		notes = append(notes, fmt.Sprintf("Coverage: dropped %d %s as uncertain.",
			dropped, plural(dropped, "block")))
	}
	if !recognizedAnything(tree) {
		notes = append(notes, "No PCM block keywords or assignments recognized in this file.")
	}
	return notes
}

// plural returns word unchanged for exactly one item and the plural form
// otherwise, so every count in a note agrees with its noun.
func plural(count int, word string) string {
	if count == 1 {
		return word
	}
	return word + "s"
}

// countLines counts the lines the parser read: every line the parse
// produced a statement for was read, and a line whose quoting does not
// close was skipped as unreliable. The first statement on a line carries
// the line's whole text — an inline repeat's body fragments share their
// opener's line — so its quoting state is the line's.
func countLines(tree *syntax.Tree) (read, skipped int) {
	seen := make(map[int]bool)
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if seen[stmt.Line] {
			return
		}
		seen[stmt.Line] = true
		read++
		if _, ok := statementLine(stmt); !ok {
			skipped++
		}
	})
	return read, skipped
}

// recognizedAnything reports whether the parser recognized any line as a
// PCM statement form: a keyword form — if, for, repeat, selectCase, case,
// else, a closer, goto, a label — even when degraded, because the parser
// matched the form and names the defect it found; a clean command line; or
// an assignment shape the classifier matched before rejecting a part of
// the assignment. A degraded command line the parser could not shape — no
// keyword, no assignment form, and an expression that does not parse — is
// unrecognized, and so is a line whose quoting does not close: it never
// reaches classification, and the parser names only its string defect.
func recognizedAnything(tree *syntax.Tree) bool {
	recognized := false
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stmt.Kind != syntax.Expression || !stmt.Degraded || stmt.AssignmentShaped {
			recognized = true
		}
	})
	return recognized
}
