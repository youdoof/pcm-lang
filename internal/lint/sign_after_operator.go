package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The sign-after-operator check (docs/grammar.md, quirk 74). A minus or a
// plus that follows a binary operator has no operand before it: the
// grouping model reads a sign only at the start of a slot, a group, or an
// argument, so the minus after x >= or a spaced * is a subtraction with
// nothing on its left, and a plus there is an addition with nothing on its
// left. The reference never reads it as a sign either (Linter-only).
//
// The check reads the typed trees the parser carried, the same slots the
// expression checks read. A glued minus after a one-character operator,
// such as *- in 2*-3 or *+ in 2*+3, lexes as one invalid token and never reaches a tree;
// quirk 44 reports it alone.

const (
	minusAfterOperatorMessage = "The minus after the operator %s is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a %s (-1)."
	plusAfterOperatorMessage  = "The plus after the operator %s is not a sign here: it has no operand before it. Drop the plus, as in a %s 1."
)

// signAfterOperatorFindings reports quirk 74 once per statement: the first
// binary operator whose right operand starts with a unary sign, in the statement's
// evaluated expressions. The message follows the sign it found.
func signAfterOperatorFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if op, sign, found := firstSignAfterOperator(units); found {
			message := minusAfterOperatorMessage
			if sign == "+" {
				message = plusAfterOperatorMessage
			}
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(message, op, op), CheckSignAfterOperator})
		}
	})
	return findings
}

// firstSignAfterOperator returns the operator of the first binary node, in
// the units' written order, whose right operand starts with a unary sign,
// and that sign.
func firstSignAfterOperator(units []*syntax.Expr) (op, sign string, found bool) {
	for _, unit := range units {
		// In order, a binary node comes after its left operand, so the
		// first match is the first sign as written.
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if !found && e.Kind == syntax.BinaryExpr {
				if lead := leftmostOperand(e.Y); isUnarySign(lead) {
					op, sign, found = e.Text, lead.Text, true
				}
			}
		})
		if found {
			return op, sign, true
		}
	}
	return "", "", false
}

// leftmostOperand returns the operand written first in e: a right operand
// that continues into a higher-tier operator, as -1 * 2 does in 3 - -1 * 2,
// is a binary node whose leftmost leaf is the sign.
func leftmostOperand(e *syntax.Expr) *syntax.Expr {
	for e != nil && e.Kind == syntax.BinaryExpr {
		e = e.X
	}
	return e
}

// isUnarySign reports a unary minus or plus node.
func isUnarySign(e *syntax.Expr) bool {
	return e != nil && e.Kind == syntax.UnaryExpr && (e.Text == "-" || e.Text == "+")
}
