package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The first-= split's messages (quirk 42). A command line is cut at its
// first = character, not at an operator token, unless a quote or an opening
// parenthesis comes first (Linter-only); each message names what that cut
// makes of the line and the fix. None of them states a runtime outcome:
// the split is the parser's contract, and what CALYPSO does with these
// lines differs by shape, so the guide carries it (docs/lint.md).
const (
	comparisonSplitMessage        = "This line reads as a comparison, but the linter splits a command line at its first =, so it reads as an assignment to %s. Use == only in a condition; write a single = to assign."
	comparisonInvalidSplitMessage = "The linter splits this line at its first =, inside ==, so the assignment target is %s, which is not a parameter name. Use == only in a condition."
	orderingSplitMessage          = "The linter splits this line at its first =, inside %s, so the assignment target is %s, which is not a parameter name. Use %s only in a condition."
	chainedSplitMessage           = "This line has a second =. The linter splits an assignment at its first =, so the value %s is not one expression. Assign each parameter on its own line."
	guardedSplitMessage           = "A quote or an opening parenthesis comes before the = on this line, so the linter reads it as one expression, not an assignment. Write the target as a name, or a name with an index, with no quote or parenthesis before the =."
)

// statementSplitFindings reports quirk 42's error for each command line
// whose first-= split differs from the assignment or comparison it spells:
// a statement-level ==, >= or <=, a second lone = in the value, and a quote
// or parenthesis before the =. The parser records the split as structure,
// so the check reads the verdict, not diagnostic text.
//
// A guarded line whose guard is a quote — the only quote-before-= shape a
// name target can hold is a string-literal index — yields to quirk 34,
// whose fix (drop the quotes) also turns the line into an assignment, and an
// unbalanced line yields to the group findings.
func statementSplitFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || stmt.Kind == syntax.Label {
			return
		}
		if stmt.Split == syntax.SplitPlain {
			return
		}
		// An unbalanced line keeps the group findings, as quirk 37 does:
		// the split's text is that group shape, not a value to name.
		if scan := scanShape(line.maskedCode); !scan.balanced {
			return
		}
		var message string
		switch stmt.Split {
		case syntax.SplitComparison:
			if stmt.Kind == syntax.Assignment {
				message = fmt.Sprintf(comparisonSplitMessage, stmt.SplitText)
			} else {
				message = fmt.Sprintf(comparisonInvalidSplitMessage, stmt.SplitText)
			}
		case syntax.SplitOrdering:
			op := ">="
			if strings.HasSuffix(stmt.SplitText, "<") {
				op = "<="
			}
			message = fmt.Sprintf(orderingSplitMessage, op, stmt.SplitText, op)
		case syntax.SplitChained:
			message = fmt.Sprintf(chainedSplitMessage, stmt.SplitText)
		case syntax.SplitGuarded:
			before, _, _ := strings.Cut(line.maskedCode, "=")
			if !strings.Contains(before, "(") && hasStringLiteralIndex(line.maskedCode) {
				return // quirk 34 owns the line
			}
			message = guardedSplitMessage
		default:
			return
		}
		findings = append(findings, Finding{stmt.Line, Error, message, CheckFirstEqualsSplit})
	})
	return findings
}
