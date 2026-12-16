package lint

import (
	"fmt"
	"strconv"
	"strings"

	"pcm-lang/internal/syntax"
)

// The number-spelling check (docs/grammar.md, quirk 85). A PCM number is
// digits with at most one decimal point. A signed exponent such as 1e-5
// lexes as a digit-led name, the sign, and a number, and inside a longer
// expression the reference cuts it at its sign the same way. A number
// that starts with its decimal point, such as .5, is no number token; the
// parser builds it inside a longer expression only so this check can name
// it. A spelling that fills its slot, a group, a call argument, or an index
// alone is read by the reference's whole-slot number shortcut instead, so
// it keeps today's reading until the number reader is settled: a whole
// exponent stays silent, and a whole leading dot keeps its parse failure.

const leadingDotMessage = "The number %s starts with its decimal point, but a PCM number starts with a digit. Write 0%s."

const signedExponentMessage = "The number %s is written with an exponent, but a PCM number is digits with at most one decimal point, so the %s splits it into %s and %s. Write the plain decimal %s."

// numberSpellingFindings reports quirk 85 once per statement: the first
// split exponent in written order.
func numberSpellingFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		if message, found := numberSpellingFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, message, CheckNumberSpelling})
		}
	})
	return findings
}

// numberSpellingFirst returns the message for the first spelling, in
// written order: a leading-dot number, which the parser builds only inside
// a longer expression, or an exponent sign that does not belong to a
// whole-slot spelling.
func numberSpellingFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		whole := wholeExponents(unit)
		message := ""
		walkExprInOrder(unit, func(e *syntax.Expr) {
			switch {
			case message != "":
			case e.Kind == syntax.NumberExpr && strings.HasPrefix(e.Text, "."):
				message = fmt.Sprintf(leadingDotMessage, e.Text, e.Text)
			case e.Kind == syntax.BinaryExpr && e.Exponent != "" && !whole[e]:
				message = signedExponentText(e)
			}
		})
		if message != "" {
			return message, true
		}
	}
	return "", false
}

// wholeExponents returns the exponent nodes that are the whole of an
// evaluated text: the unit itself, a group's inner expression, a call
// argument, or an index expression.
func wholeExponents(unit *syntax.Expr) map[*syntax.Expr]bool {
	whole := map[*syntax.Expr]bool{}
	mark := func(e *syntax.Expr) {
		if isWholeExponent(e) {
			whole[e] = true
		}
	}
	mark(unit)
	walkExprInOrder(unit, func(e *syntax.Expr) {
		switch e.Kind {
		case syntax.GroupExpr:
			mark(e.X)
		case syntax.IndexExpr:
			mark(e.Y)
		case syntax.CallExpr:
			for _, arg := range e.Args {
				mark(arg)
			}
		}
	})
	return whole
}

// isWholeExponent reports an exponent node whose operands are only the
// spelling's own parts: the digit-led name, under a leading sign or not,
// and the number after the sign.
func isWholeExponent(e *syntax.Expr) bool {
	if e == nil || e.Kind != syntax.BinaryExpr || e.Exponent == "" || e.Y.Kind != syntax.NumberExpr {
		return false
	}
	left := e.X
	if left.Kind == syntax.UnaryExpr && left.Text == "-" {
		left = left.X
	}
	return left.Kind == syntax.NameExpr
}

// signedExponentText states the split and the plain decimal the spelling
// means.
func signedExponentText(e *syntax.Expr) string {
	spelling := e.Exponent
	cut := strings.LastIndexAny(spelling, "+-")
	value, _ := strconv.ParseFloat(strings.NewReplacer("d", "e", "D", "e").Replace(spelling), 64)
	return fmt.Sprintf(signedExponentMessage, spelling, e.Text, spelling[:cut], spelling[cut+1:], strconv.FormatFloat(value, 'f', -1, 64))
}
