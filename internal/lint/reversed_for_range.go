package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// Quirk 86's warnings, the for twin of quirk 12's reversed case range. The
// default-step message states the outcome observed on a build. A written
// positive step was observed to run no pass too, but its message still
// names only the defect and the fix (a message change is its own ticket).
const (
	reversedForRangeMessage = "This for range %s to %s starts above its end and has no step, so the index counts up and the loop body never runs. Swap the start and end values, or count down with a negative step."
	reversedForStepMessage  = "This for range %s to %s starts above its end, and its step %s counts up. Swap the start and end values, or count down with a negative step."
)

// reversedForRangeFindings warns about a for header whose start and end are
// plain numbers, the start above the end, and whose step is absent or a
// plain positive number (quirk 86). The index starts past the end in the
// direction it counts, so the loop runs no pass and gives no warning
// (Observed for both the default step and a written one). A
// negative step makes the range legal, and a field the shape cannot read
// as a number is not statically visible.
//
// It reads the typed header node, so only a sound header that quirk 5 does
// not flag takes part: a faulted header is quirk 20's and a shifted one
// quirk 5's. A step of 0 is quirk 9's alone.
func reversedForRangeFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stmt.Kind != syntax.For || stmt.ForFault != syntax.ForSound || forHeaderShifted(stmt) {
			return
		}
		start, startOk := plainNumberValue(stmt.StartExpr)
		end, endOk := plainNumberValue(stmt.EndExpr)
		if !startOk || !endOk || start <= end {
			return
		}
		message := fmt.Sprintf(reversedForRangeMessage, strings.TrimSpace(stmt.Start), strings.TrimSpace(stmt.End))
		if stmt.StepExpr != nil {
			step, stepOk := plainNumberValue(stmt.StepExpr)
			if !stepOk || step <= 0 {
				return
			}
			message = fmt.Sprintf(reversedForStepMessage, strings.TrimSpace(stmt.Start), strings.TrimSpace(stmt.End), strings.TrimSpace(stmt.Step))
		}
		findings = append(findings, Finding{stmt.Line, Warning, message, CheckReversedForRange})
	})
	return findings
}

// plainNumberValue reads a field tree that is one plain decimal number,
// or one with a leading sign, as the value it spells.
func plainNumberValue(expr *syntax.Expr) (float64, bool) {
	negate := false
	if expr != nil && expr.Kind == syntax.UnaryExpr && (expr.Text == "-" || expr.Text == "+") {
		negate, expr = expr.Text == "-", expr.X
	}
	if expr == nil || expr.Kind != syntax.NumberExpr {
		return 0, false
	}
	value, ok := newDecimal(expr.Text)
	if negate {
		value = -value
	}
	return value, ok
}
