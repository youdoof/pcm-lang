package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// forFieldMessage is the for header verdict's error for a field the split
// leaves that is not one expression. Documented: the manual writes the loop
// as for index=start to end [step] (pp. 1-125–1-126).
const forFieldMessage = "The %s value of this for header, %s, is not one expression. Write the header as for index = start to end, with an optional step increment."

// forHeaderShifted reports whether quirk 5 flags the statement: a for
// header whose split does not land on the keywords it writes. Such a
// header's fields are not the ones written, so quirk 5 speaks for it alone
// and every other check on the header yields.
func forHeaderShifted(stmt *syntax.Stmt) bool {
	return stmt.Kind == syntax.For && syntax.ForSplitShifted(forHeaderText(stmt.Text))
}

// forHeaderUnits returns a sound for header's field trees in written order
// (start, end, then the step when the header has one), or nil when a
// field has no tree, by a fault or by a name such as a$b (ForWideName), and
// the header keeps the masked line scan.
func forHeaderUnits(stmt *syntax.Stmt) []*syntax.Expr {
	if stmt.ForFault != syntax.ForSound {
		return nil
	}
	units := []*syntax.Expr{stmt.StartExpr, stmt.EndExpr}
	if stmt.StepExpr != nil {
		units = append(units, stmt.StepExpr)
	}
	return units
}

// The verdict's other messages: a field the split leaves empty, a header
// with no to anywhere, and a start field with no index name and = before
// the start value.
const (
	forFieldEmptyMessage = "This for header has no %s value. Write the header as for index = start to end, with an optional step increment."
	forNoToMessage       = "This for header has no to, so it has no end value. Write the header as for index = start to end, with an optional step increment."
	forNoIndexMessage    = "This for header does not start with an index name and =. Write the header as for index = start to end, with an optional step increment."
)

// forHeaderFinding reports the for header verdict, a default error, for a
// header whose split leaves a field that is not one expression.
//
// It composes with the checks that already speak for the header the way
// quirk 37's value-slot verdict does: a header quirk 5 flags is quirk 5's
// alone, because its fields are not the ones written; a header holding
// merged operator characters (quirk 44) or a number written with a comma
// (quirk 45) keeps that finding; and an unbalanced header keeps the group
// findings, because the field failure is that group shape.
func forHeaderFinding(stmt *syntax.Stmt) (Finding, bool) {
	if stmt.ForFault == syntax.ForSound || stmt.ForFault == syntax.ForWideName || forHeaderShifted(stmt) {
		return Finding{}, false
	}
	if _, merged := mergedOperatorFinding(stmt); merged {
		return Finding{}, false
	}
	if _, comma := decimalCommaFinding(stmt); comma {
		return Finding{}, false
	}
	masked, _ := maskStrings(stmt.Text)
	if scan := scanShape(masked); !scan.balanced {
		return Finding{}, false
	}
	return Finding{stmt.Line, Error, forFaultMessage(stmt), CheckMalformedForHeader}, true
}

// forFaultMessage words the verdict for the header's first fault: a
// missing to, a missing index and =, or the first field that is empty or
// not one expression, in the order the documented form reads.
func forFaultMessage(stmt *syntax.Stmt) string {
	var field, text string
	switch stmt.ForFault {
	case syntax.ForNoTo:
		return forNoToMessage
	case syntax.ForNoIndex:
		return forNoIndexMessage
	case syntax.ForStartFailed:
		field, text = "start", stmt.Start
	case syntax.ForEndFailed:
		field, text = "end", stmt.End
	default:
		field, text = "step", stmt.Step
	}
	if text == "" {
		return fmt.Sprintf(forFieldEmptyMessage, field)
	}
	return fmt.Sprintf(forFieldMessage, field, text)
}
