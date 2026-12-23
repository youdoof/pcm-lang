package lint

import (
	"pcm-lang/internal/syntax"
)

// forHeaderSplitMessage is quirk 5's warning. Linter-only: it names the
// linter's split model, not a verified runtime outcome.
const forHeaderSplitMessage = "This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling."

// forHeaderSplitFindings reports quirk 5, a default warning: a for header
// whose split at the first to and the first step anywhere in the header —
// case folded, no word boundaries, quoted text included — does not land on
// the keywords the header writes. A to or step
// inside a name or quoted text then shifts the split: the index, start, end
// or step changes, or the header cannot be split at all.
//
// A header the strict reading rejects — trailing text, a second step, no
// to — is judged against the keywords it writes as whole words outside
// quoted text. The gate is the header's own text, never the statement's
// Degraded, so a broken closer draws nothing from quirk 5.
func forHeaderSplitFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stmt.Kind == syntax.For && syntax.ForSplitShifted(forHeaderText(stmt.Text)) {
			findings = append(findings, Finding{stmt.Line, Warning, forHeaderSplitMessage, CheckForHeaderSplit})
		}
	})
	return findings
}
