package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The misplaced-not checks (docs/grammar.md, quirks 79 and 80). Negation
// reads only at the start of an expression or of a group, and it applies to
// the single operand after it. Two shapes follow from that:
//
//   - A not that follows a binary operator or a logical word, as in
//     a and not b or x == not y, does not start an operand. The reference
//     breaks the expression there, so the line does not evaluate (quirk 79,
//     an error).
//   - A not in front of an unparenthesized comparison or arithmetic, as in
//     not x > 0, negates x before the operator is applied. The linter's
//     grouping model binds it the same way, so the line is not misgrouped;
//     the shape is only suspicious, and it is a warning (quirk 80).
//
// Both checks read the typed trees the parser carried, over the same
// expression units as the grouping checks. A statement whose slots did not
// parse has no tree, so it draws neither check.

const notAfterOperatorMessage = "The not after the operator %s is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in a %s (not b)."

const notBeforeOperatorMessage = "The not on this line negates only the operand after it, so the %s then works on that result. Write the negation around the whole expression, as in not (x %s 0)."

// misplacedNotFindings reports quirks 79 and 80 once per statement each: the
// first not, in the statement's written order, that a finding names.
func misplacedNotFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if op, found := notAfterOperatorFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(notAfterOperatorMessage, op, op), CheckNotAfterOperator})
		}
		if op, found := notBeforeOperatorFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Warning, fmt.Sprintf(notBeforeOperatorMessage, op, op), CheckNotBeforeComparison})
		}
	})
	return findings
}

// notAfterOperatorFirst returns the operator of the first binary node whose
// right operand is a not: the not then has no operand start on its left.
func notAfterOperatorFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		op, found := "", false
		walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
			if !found && e.Kind == syntax.BinaryExpr && isNotExpr(e.Y) {
				op, found = e.Text, true
			}
		})
		if found {
			return op, true
		}
	}
	return "", false
}

// notBeforeOperatorFirst returns the operator of the first comparison or
// arithmetic node whose left operand is a not. A group on the left of the
// not is its own node, so a parenthesized comparison never matches.
func notBeforeOperatorFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		op, found := "", false
		walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
			if !found && e.Kind == syntax.BinaryExpr && isNotExpr(e.X) && takesNegatedOperand(e.Text) {
				op, found = e.Text, true
			}
		})
		if found {
			return op, true
		}
	}
	return "", false
}

// isNotExpr reports a prefix not node.
func isNotExpr(e *syntax.Expr) bool {
	return e != nil && e.Kind == syntax.UnaryExpr && strings.EqualFold(e.Text, "not")
}

// takesNegatedOperand reports a comparison or arithmetic operator: the ones
// a not before them negates the operand of, rather than the whole result.
// The logical operators read a truth value either way and are not here.
func takesNegatedOperand(op string) bool {
	switch op {
	case "+", "-", "*", "/", "**":
		return true
	}
	return isComparisonOperator(op)
}
