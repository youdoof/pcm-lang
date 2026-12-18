package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The digit-led operand check (docs/grammar.md, quirk 89). A parameter name
// cannot start with a digit ("What are variables and parameters in PCM?",
// p. 1-10, and "PCM syntax", p. 1-60), and a PCM number is digits with at
// most one decimal point. The lexer reads a digit-led run that is no plain
// number as one name, so an operand whose plain number runs straight into a
// letter or an underscore, such as 2offset, is a name node starting with a
// digit. The message states only that defect: what value CALYPSO reads for
// it is guide prose (docs/lint.md).

const digitLedOperandMessage = "The operand %s starts with a digit, so it is not a parameter name. Write a number as digits with at most one decimal point, and start a parameter name with a letter."

// digitLedOperandFindings reports the first digit-led operand per
// statement, in written order.
func digitLedOperandFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if operand, found := digitLedOperandFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(digitLedOperandMessage, operand), CheckDigitLedOperand})
		}
	})
	return findings
}

// digitLedOperandFirst returns the first name node, in written order, whose
// plain number runs into a letter or an underscore. The exponent family is
// quirk 85's: an unsigned exponent such as 1e5 is one name, and a signed
// one such as 1e-5 starts with the name its sign node keeps the spelling
// of. A call's name is no operand: the call-name check speaks for it.
func digitLedOperandFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		skip := map[*syntax.Expr]bool{}
		walkExprInOrder(unit, func(e *syntax.Expr) {
			switch {
			case e.Kind == syntax.BinaryExpr && e.Exponent != "":
				skip[rightmostOperand(e.X)] = true
			case e.Kind == syntax.CallExpr:
				skip[e.X] = true
			}
		})
		operand := ""
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if operand == "" && e.Kind == syntax.NameExpr && !skip[e] &&
				!exponentNumber.MatchString(e.Text) && isDigitLedOperand(e.Text) {
				operand = e.Text
			}
		})
		if operand != "" {
			return operand, true
		}
	}
	return "", false
}

// rightmostOperand returns the operand written last in e: the lexer splits
// a signed exponent at its sign, so the name before the sign is the last
// operand of the sign node's left side.
func rightmostOperand(e *syntax.Expr) *syntax.Expr {
	for {
		switch e.Kind {
		case syntax.BinaryExpr:
			e = e.Y
		case syntax.UnaryExpr:
			e = e.X
		default:
			return e
		}
	}
}

// isDigitLedOperand reports a run that starts with a plain number, digits
// with at most one period, followed directly by a letter or an underscore.
func isDigitLedOperand(text string) bool {
	if text == "" || !isDigit(text[0]) {
		return false
	}
	i, periods := 0, 0
	for i < len(text) && (isDigit(text[i]) || text[i] == '.' && periods == 0) {
		if text[i] == '.' {
			periods++
		}
		i++
	}
	return i < len(text) && (text[i] == '_' || isASCIILetter(text[i]))
}

func isASCIILetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
