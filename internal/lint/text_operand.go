package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The text-operand check (docs/grammar.md, quirk 84). Text is never
// converted to a number: of the arithmetic operators, only + takes a text
// operand, and it joins both sides as text. A -, *, /, or ** with a text
// operand gives no value. A leading minus is subtraction from zero, so it
// counts as a - with its operand on the right. A leading plus directly
// before quoted text, as a whole slot, gives a value that is neither the
// number nor the text; a leading plus anywhere else is not judged.

const leadingPlusTextMessage = "The + before the quoted text %s gives a value that is neither the number nor the text. Drop the + to keep the text, or the quotes to get the number."

const textOperandMessage = "The %s has text as an operand, %s, and text is never converted to a number, so the arithmetic gives no value. Write the number without quotes, or put arithmetic that follows joined text in parentheses."

// textOperandFindings reports quirk 84 once per statement: the first
// arithmetic operator, in written order, with a text operand.
func textOperandFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if message, found := textOperandFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, message, CheckTextInArithmetic})
		}
	})
	return findings
}

// textOperandFirst returns the message for the first shape, in written
// order: a slot that is a leading plus on quoted text, or a -, *, /, or **
// node with a text operand, named with that operand as the tree renders it.
func textOperandFirst(units []*syntax.Expr) (message string, found bool) {
	for _, unit := range units {
		if unit.Kind == syntax.UnaryExpr && unit.Text == "+" && unit.X != nil && unit.X.Kind == syntax.StringExpr {
			return fmt.Sprintf(leadingPlusTextMessage, unit.X.String()), true
		}
		var op, operand string
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if found || !numericOnly(e) {
				return
			}
			for _, side := range []*syntax.Expr{e.X, e.Y} {
				if side != nil && isText(side) {
					op, operand, found = e.Text, side.String(), true
					return
				}
			}
		})
		if found {
			return fmt.Sprintf(textOperandMessage, op, operand), true
		}
	}
	return "", false
}

// numericOnly reports whether the node is an arithmetic operator that
// takes no text: a binary -, *, /, or **, or a leading minus.
func numericOnly(e *syntax.Expr) bool {
	switch e.Kind {
	case syntax.BinaryExpr:
		return e.Text == "-" || e.Text == "*" || e.Text == "/" || e.Text == "**"
	case syntax.UnaryExpr:
		return e.Text == "-"
	}
	return false
}

// isText reports whether the expression is statically text: a quoted
// literal, a group around text, or a + with text on either side.
func isText(e *syntax.Expr) bool {
	switch e.Kind {
	case syntax.StringExpr:
		return true
	case syntax.GroupExpr:
		return isText(e.X)
	case syntax.BinaryExpr:
		return e.Text == "+" && (isText(e.X) || isText(e.Y))
	}
	return false
}
