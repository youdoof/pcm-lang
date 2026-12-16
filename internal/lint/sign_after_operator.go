package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The sign-after-operator check (docs/grammar.md, quirk 74). A minus that
// follows a binary operator has no operand before it: the grouping model
// reads a sign only at the start of a slot, a group, or an argument, so the
// minus after x >= or a spaced * is a subtraction with nothing on its left.
// The reference never reads it as a sign either (Linter-only).
//
// The check reads the typed trees the parser carried, the same slots the
// expression checks read. A glued minus after a one-character operator,
// such as *- in 2*-3, lexes as one invalid token and never reaches a tree;
// quirk 44 reports it alone.

const signAfterOperatorMessage = "The minus after the operator %s is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a %s (-1)."

// signAfterOperatorFindings reports quirk 74 once per statement: the first
// binary operator whose right operand is a unary minus, in the statement's
// evaluated expressions.
func signAfterOperatorFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if op, found := firstSignAfterOperator(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(signAfterOperatorMessage, op, op), CheckSignAfterOperator})
		}
	})
	return findings
}

// firstSignAfterOperator returns the operator of the first binary node, in
// the units' written order, whose right operand is a unary minus.
func firstSignAfterOperator(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		op, found := "", false
		walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
			if !found && e.Kind == syntax.BinaryExpr && isUnaryMinus(e.Y) {
				op, found = e.Text, true
			}
		})
		if found {
			return op, true
		}
	}
	return "", false
}

// isUnaryMinus reports a unary minus node.
func isUnaryMinus(e *syntax.Expr) bool {
	return e != nil && e.Kind == syntax.UnaryExpr && e.Text == "-"
}
