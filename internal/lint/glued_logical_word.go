package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The glued-logical-word check (docs/grammar.md, quirk 81). The reference
// takes and and or as operators only at the start of the text or right
// after a space, so a word glued to the text on its left, as in
// (a > 0)and(b > 0), is no operator there: the text around it becomes one
// operand. A tab counts as glued. The linter's parser still reads the word
// as the operator, so the tree localizes the report; the node records the
// character written before the word.
//
// A glued not needs no check of its own: in a tree, one can only follow an
// operator or a logical word, and quirk 79 names that shape.

const gluedLogicalWordMessage = "The %s is glued to the %s on its left, so it is not a logical word: and and or are operators only after a space. Put a space before the %s."

// gluedLogicalWordFindings reports quirk 81 once per statement: the first
// glued word in the statement's written order.
func gluedLogicalWordFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if word, before, found := gluedLogicalWordFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(gluedLogicalWordMessage, word, neighborName(before), word), CheckGluedLogicalWord})
		}
	})
	return findings
}

// gluedLogicalWordFirst returns the first and or or node, in written
// order, whose word has something other than a space before it.
func gluedLogicalWordFirst(units []*syntax.Expr) (word string, before byte, found bool) {
	for _, unit := range units {
		var first *syntax.Expr
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if first == nil && e.Kind == syntax.BinaryExpr && e.WordBefore != 0 && e.WordBefore != ' ' {
				first = e
			}
		})
		if first != nil {
			return first.Text, first.WordBefore, true
		}
	}
	return "", 0, false
}

// walkExprInOrder visits the nodes in the order their text is written:
// a binary node's left operand, then the node, then its right operand.
func walkExprInOrder(e *syntax.Expr, visit func(*syntax.Expr)) {
	if e == nil {
		return
	}
	walkExprInOrder(e.X, visit)
	visit(e)
	walkExprInOrder(e.Y, visit)
	for _, arg := range e.Args {
		walkExprInOrder(arg, visit)
	}
}

// neighborName names the character before a glued word as the message
// spells it.
func neighborName(c byte) string {
	if c == '\t' {
		return "tab"
	}
	return string(c)
}
