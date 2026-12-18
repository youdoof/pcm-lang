package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The misplaced-not checks (docs/grammar.md, quirks 79, 80 and 90). Negation
// reads only at the start of an expression or of a group, and it applies to
// the single operand after it. Three shapes follow from that:
//
//   - A not that follows a binary operator or a logical word, as in
//     a and not b or x == not y, does not start an operand. The reference
//     breaks the expression there, so the line does not evaluate (quirk 79,
//     an error).
//   - A not in front of an unparenthesized ordering comparison or
//     arithmetic, as in not x > 0 or not x + 1, negates x before the
//     operator is applied, so the operator works on a truth value. That is
//     an error (quirk 90): no reading of the line gives what it says.
//   - A not in front of an unparenthesized == or <>, as in not x == y, also
//     negates only x, but comparing a truth value for equality can be what
//     the author meant, so it is a warning (quirk 80).
//
// Both checks read the typed trees the parser carried, over the same
// expression units as the grouping checks. A statement whose slots did not
// parse has no tree, so it draws neither check.

const notAfterOperatorMessage = "The not after the operator %s is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in a %s (not b)."

const notBeforeOperatorMessage = "The %s on this line takes the not on its left, so it works on the negated operand, not on the whole expression. Write the negation around the whole expression, as in not (x %s 0)."

const notBeforeComparisonMessage = "The not on this line negates only the operand after it, so the %s then works on that result. Write the negation around the whole expression, as in not (x %s 0)."

// misplacedNotFindings reports quirks 79, 90 and 80 once per statement each: the
// first not, in the statement's written order, that a finding names.
func misplacedNotFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if op, found := notAfterOperatorFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(notAfterOperatorMessage, op, op), CheckNotAfterOperator})
		}
		if op, found := notBeforeFirst(units, takesNegatedOperandAsError); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(notBeforeOperatorMessage, op, op), CheckNotBeforeOperator})
		}
		if op, found := notBeforeFirst(units, isEqualityOperator); found {
			findings = append(findings, Finding{stmt.Line, Warning, fmt.Sprintf(notBeforeComparisonMessage, op, op), CheckNotBeforeComparison})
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

// notBeforeFirst returns the operator of the first binary node that takes
// matches and whose left operand is a not. A group on the left of the not is
// its own node, so a parenthesized comparison never matches.
func notBeforeFirst(units []*syntax.Expr, takes func(op string) bool) (string, bool) {
	for _, unit := range units {
		op, found := "", false
		walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
			if !found && e.Kind == syntax.BinaryExpr && isNotExpr(e.X) && takes(e.Text) {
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

// takesNegatedOperandAsError reports an ordering comparison or an arithmetic
// operator: given the truth value a not before it yields, the line cannot be
// what it says. The logical operators read a truth value either way, and
// == and <> can compare one, so neither is here.
func takesNegatedOperandAsError(op string) bool {
	switch op {
	case "+", "-", "*", "/", "**":
		return true
	}
	return isComparisonOperator(op) && !isEqualityOperator(op)
}

// isEqualityOperator reports == and <>, the comparisons a truth value can
// meaningfully take part in.
func isEqualityOperator(op string) bool {
	return op == "==" || op == "<>"
}
