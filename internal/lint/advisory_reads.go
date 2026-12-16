package lint

import (
	"math/big"
	"regexp"
	"strings"

	"pcm-lang/internal/syntax"
)

// treeReads holds what the advisory reads from parsed slot trees: the names
// read in written order before the first unknown call, and whether such a
// call was reached. A call is unknown unless it calls message; its effect
// happens after its arguments, so the reads past it are not reached.
type treeReads struct {
	names  []string
	opaque bool
}

// readTrees walks the trees in order and returns their reads. ok is false
// when a tree is missing, or holds a shape the advisory has no reading for:
// an attribute, an index or call on anything but a name, a chained index, a
// logical word standing as an operand, or a digit-led name that is not a
// number with an exponent. Such a statement degrades to its per-stop note.
func readTrees(trees ...*syntax.Expr) (reads treeReads, ok bool) {
	exponents := map[string]bool{}
	for _, tree := range trees {
		if tree == nil {
			return treeReads{}, false
		}
		signedExponents(tree, exponents)
	}
	for _, tree := range trees {
		if !readable(tree, exponents) {
			return treeReads{}, false
		}
	}
	for _, tree := range trees {
		reads.walk(tree)
	}
	return reads, true
}

// signedExponents records the digit-led name each signed exponent in the
// tree starts with: the lexer splits 1e-5 into the name 1e, the sign and
// the number, and the sign's node keeps the whole spelling.
func signedExponents(e *syntax.Expr, names map[string]bool) {
	if e == nil {
		return
	}
	if e.Exponent != "" {
		names[e.Exponent[:strings.IndexAny(e.Exponent[1:], "+-")+1]] = true
	}
	signedExponents(e.X, names)
	signedExponents(e.Y, names)
	for _, arg := range e.Args {
		signedExponents(arg, names)
	}
}

func readable(e *syntax.Expr, exponents map[string]bool) bool {
	switch e.Kind {
	case syntax.AttrExpr:
		return false
	case syntax.NameExpr:
		if isDigit(e.Text[0]) {
			return exponentNumber.MatchString(e.Text) || exponents[e.Text]
		}
		switch strings.ToLower(e.Text) {
		case "and", "or", "not":
			return false
		}
		return true
	case syntax.IndexExpr:
		return e.X.Kind == syntax.NameExpr && !isDigit(e.X.Text[0]) && readable(e.X, exponents) && readable(e.Y, exponents)
	case syntax.CallExpr:
		if e.X.Kind != syntax.NameExpr || isDigit(e.X.Text[0]) {
			return false
		}
		for _, arg := range e.Args {
			if !readable(arg, exponents) {
				return false
			}
		}
		return true
	case syntax.UnaryExpr, syntax.GroupExpr:
		return readable(e.X, exponents)
	case syntax.BinaryExpr:
		return readable(e.X, exponents) && readable(e.Y, exponents)
	}
	return true
}

func (r *treeReads) read(name string) {
	if !r.opaque {
		r.names = append(r.names, name)
	}
}

func (r *treeReads) walk(e *syntax.Expr) {
	switch e.Kind {
	case syntax.NameExpr:
		if !isDigit(e.Text[0]) {
			r.read(e.Text)
		}
	case syntax.IndexExpr:
		// A literal index keys the element; any other index cannot be
		// resolved to a key, so only its own reads are checked.
		if index, ok := literalIndex(e.Y); ok {
			r.read(e.X.Text + "[" + index + "]")
			return
		}
		r.walk(e.Y)
	case syntax.CallExpr:
		for _, arg := range e.Args {
			r.walk(arg)
		}
		r.opaque = r.opaque || e.X.Text != "message"
	case syntax.UnaryExpr, syntax.GroupExpr:
		r.walk(e.X)
	case syntax.BinaryExpr:
		r.walk(e.X)
		r.walk(e.Y)
	}
}

// exponentNumber matches a number with an exponent and no sign, which the
// lexer reads as one digit-led name.
var exponentNumber = regexp.MustCompile(`^[0-9]+(?:\.[0-9]*)?[eEdD][0-9]+$`)

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// literalIndex returns the spelling of an index that is one number,
// optionally negated: the only index whose key an indexed write can
// register and a later read can match (see elementKey).
func literalIndex(e *syntax.Expr) (string, bool) {
	sign := ""
	if e.Kind == syntax.UnaryExpr && e.Text == "-" {
		sign, e = "-", e.X
	}
	switch {
	case e.Kind == syntax.NumberExpr, e.Kind == syntax.NameExpr && isDigit(e.Text[0]):
		return sign + e.Text, true
	case e.Kind == syntax.BinaryExpr && e.Exponent != "" && e.Y.Kind == syntax.NumberExpr:
		// A signed exponent, 1e-5, is the digit-led name, the sign and the
		// number; a leading minus is the name's own sign.
		if sign == "" && e.X.Kind == syntax.UnaryExpr && e.X.Text == "-" {
			sign = "-"
		}
		return sign + e.Exponent, true
	}
	return "", false
}

// plainIndex matches a literal index with no exponent, splitting its sign,
// integer digits and fraction digits.
var plainIndex = regexp.MustCompile(`^(-?)([0-9]*)(?:\.([0-9]*))?$`)

// elementKey returns the advisory key for a read or written name. The
// reference keys an element by its index value rounded down (SRC-EXP-30,
// source-read only), so a literal index without an exponent is rewritten as
// that integer: PX[2.0], PX[02] and PX[2.9] are all PX[2], and PX[-0.5] is
// PX[-1]. Every other name, an exponent literal's included, keys as written.
func elementKey(name string) string {
	open := strings.IndexByte(name, '[')
	if open < 0 || !strings.HasSuffix(name, "]") {
		return name
	}
	parts := plainIndex.FindStringSubmatch(name[open+1 : len(name)-1])
	if parts == nil {
		return name
	}
	// The digits always parse; the leading 0 covers an empty integer part.
	whole, _ := new(big.Int).SetString("0"+parts[2], 10)
	if parts[1] == "-" {
		if strings.Trim(parts[3], "0") != "" {
			whole.Add(whole, big.NewInt(1))
		}
		whole.Neg(whole)
	}
	return name[:open] + "[" + whole.String() + "]"
}

// provenComparison reports an if condition the runtime guarantees resolves
// to exactly one branch: a comparison of two numeric literals that is the
// whole condition, groups aside. An operand may be grouped; a signed operand
// keeps its sign only inside its own group, with the number straight after
// the sign.
func provenComparison(cond *syntax.Expr) bool {
	cond = ungroup(cond)
	if cond.Kind != syntax.BinaryExpr {
		return false
	}
	switch cond.Text {
	case "<", ">", "<>", "==", ">=", "<=":
		return provenOperand(cond.X) && provenOperand(cond.Y)
	}
	return false
}

func provenOperand(e *syntax.Expr) bool {
	if e.Kind == syntax.GroupExpr {
		e = ungroup(e)
		if e.Kind == syntax.UnaryExpr && e.Text == "-" {
			e = e.X
		}
	}
	return e.Kind == syntax.NumberExpr || e.Kind == syntax.NameExpr && exponentNumber.MatchString(e.Text)
}

func ungroup(e *syntax.Expr) *syntax.Expr {
	for e.Kind == syntax.GroupExpr {
		e = e.X
	}
	return e
}
