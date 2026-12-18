package syntax

import "strings"

// ExprKind names the kinds of expression nodes.
type ExprKind string

const (
	NumberExpr  ExprKind = "number"
	StringExpr  ExprKind = "string"
	BooleanExpr ExprKind = "boolean"
	NameExpr    ExprKind = "name"
	CallExpr    ExprKind = "call"
	IndexExpr   ExprKind = "index"
	AttrExpr    ExprKind = "attr"
	GroupExpr   ExprKind = "group"
	UnaryExpr   ExprKind = "unary"
	BinaryExpr  ExprKind = "binary"
	// CaseTestExpr stands for the selection's test as the left operand of
	// a case part's rebuilt is comparison (see CasePart). It names nothing
	// and reads nothing.
	CaseTestExpr ExprKind = "casetest"
)

// Expr is one node of a parsed expression. Leaves carry their token text
// as written; operators and groups carry their operands; calls carry
// their argument list. The grouping is the Grammar document's tiering
// model, so the tree is what the grouping checks evaluate against.
type Expr struct {
	Kind ExprKind
	Text string // token as written: literal, name, operator, or attribute

	X    *Expr   // unary operand, binary left operand, group inner, index base, attribute receiver, callee
	Y    *Expr   // binary right operand, index expression
	Args []*Expr // call arguments

	// WordBefore is, for a binary and or or, the character written right
	// before the word, or 0 at the start of the slot's text. Anything but a
	// space means the word is glued on its left (quirk 81).
	WordBefore byte

	// Exponent is, for a binary + or -, the number spelling with an
	// exponent the sign was written inside, such as 1e-5, which the lexer
	// splits into a digit-led name, the sign, and a number; empty
	// otherwise (quirk 85).
	Exponent string
}

// String renders the expression in a canonical fully grouped form: every
// unary and binary node parenthesizes itself, and a group adds its own
// pair unless it wraps an operator node, which already parenthesizes
// itself. Calls, indexes, and attributes render in their written shape.
func (e *Expr) String() string {
	switch e.Kind {
	case GroupExpr:
		if e.X.Kind == UnaryExpr || e.X.Kind == BinaryExpr {
			return e.X.String()
		}
		return "(" + e.X.String() + ")"
	case UnaryExpr:
		if e.Text == "-" {
			return "(-" + e.X.String() + ")"
		}
		return "(" + e.Text + " " + e.X.String() + ")"
	case BinaryExpr:
		return "(" + e.X.String() + " " + e.Text + " " + e.Y.String() + ")"
	case CallExpr:
		parts := make([]string, len(e.Args))
		for i, arg := range e.Args {
			parts[i] = arg.String()
		}
		return e.X.String() + "(" + strings.Join(parts, ", ") + ")"
	case IndexExpr:
		return e.X.String() + "[" + e.Y.String() + "]"
	case AttrExpr:
		return e.X.String() + "." + e.Text
	case CaseTestExpr:
		return "(test)"
	}
	return e.Text
}

// parseExpr parses one expression from tokens under the Grammar
// document's grouping model: not applies to the operand that follows it,
// a leading sign takes the whole multiplication tier after it, ** reduces
// first, * and / reduce next, and the remaining binary operators form one
// flat tier, each tier reading left to right.
// When the tokens are not one well-formed expression it returns nil and
// the degraded shape's message: unclosed group, surplus closer, or
// malformed expression.
func parseExpr(tokens []token) (*Expr, string) {
	p := &exprParser{tokens: tokens}
	e := p.expr()
	if e == nil {
		if p.problem == "" {
			p.problem = "malformed expression"
		}
		return nil, p.problem
	}
	if p.pos != len(p.tokens) {
		if leftover := p.tokens[p.pos]; leftover.kind == tkPunct &&
			(leftover.text == ")" || leftover.text == "]") {
			return nil, "surplus closer"
		}
		return nil, "malformed expression"
	}
	return e, ""
}

type exprParser struct {
	tokens  []token
	pos     int
	problem string
}

// fail records the first problem seen, so the diagnostics name the
// shape that broke the expression.
func (p *exprParser) fail(problem string) {
	if p.problem == "" {
		p.problem = problem
	}
}

func (p *exprParser) peek() (token, bool) {
	if p.pos >= len(p.tokens) {
		return token{}, false
	}
	return p.tokens[p.pos], true
}

// isFlatOp reports whether the token joins two operands in the flat
// tier: the inventory's remaining binary operators, or the folded
// logical words and / or.
func isFlatOp(tok token) bool {
	if tok.kind == tkOp {
		switch tok.text {
		case "+", "-", "<", ">", "==", "<>", ">=", "<=":
			return true
		}
		return false
	}
	if tok.kind == tkName {
		switch strings.ToLower(tok.text) {
		case "and", "or":
			return true
		}
	}
	return false
}

// expr parses the flat tier: + - < > <> == >= <= and or, left to right. A
// sign at the start of the expression, a slot, a group, or an argument
// is subtraction from (or addition to) zero in the flat tier, so it takes
// the whole multiplication tier that follows it: -2**2 is -(2**2) and
// -a * b is -(a * b); a leading plus reads the same way. A sign after an
// operator is not this sign; unary reads it as an operand, and the
// grouping checks report it.
func (p *exprParser) expr() *Expr {
	var left *Expr
	if tok, ok := p.peek(); ok && isSign(tok) {
		p.pos++
		operand := p.mulTier()
		if operand == nil {
			return nil
		}
		left = &Expr{Kind: UnaryExpr, Text: tok.text, X: operand}
	} else {
		left = p.mulTier()
	}
	if left == nil {
		return nil
	}
	for {
		tok, ok := p.peek()
		if !ok || !isFlatOp(tok) {
			return left
		}
		p.pos++
		right := p.mulTier()
		if right == nil {
			return nil
		}
		left = &Expr{Kind: BinaryExpr, Text: tok.text, X: left, Y: right}
		if tok.kind == tkName {
			left.WordBefore = tok.before
		}
		left.Exponent = tok.exponent
	}
}

// isSign reports a minus or plus operator token, the two that read as a
// sign at the start of an operand.
func isSign(tok token) bool {
	return tok.kind == tkOp && (tok.text == "-" || tok.text == "+")
}

// mulTier parses the * and / tier, left to right.
func (p *exprParser) mulTier() *Expr {
	left := p.powTier()
	if left == nil {
		return nil
	}
	for {
		tok, ok := p.peek()
		if !ok || tok.kind != tkOp || (tok.text != "*" && tok.text != "/") {
			return left
		}
		p.pos++
		right := p.powTier()
		if right == nil {
			return nil
		}
		left = &Expr{Kind: BinaryExpr, Text: tok.text, X: left, Y: right}
	}
}

// powTier parses the ** tier, left to right.
func (p *exprParser) powTier() *Expr {
	left := p.unary()
	if left == nil {
		return nil
	}
	for {
		tok, ok := p.peek()
		if !ok || tok.kind != tkOp || tok.text != "**" {
			return left
		}
		p.pos++
		right := p.unary()
		if right == nil {
			return nil
		}
		left = &Expr{Kind: BinaryExpr, Text: tok.text, X: left, Y: right}
	}
}

// unary parses a prefix not, and a sign where an operand must stand
// after an operator or another prefix: the sign after an operator is
// the one the grouping checks report (quirk 74), and parseExpr's leading
// sign never reaches here. Each prefix applies to the operand that
// follows, stacking.
func (p *exprParser) unary() *Expr {
	tok, ok := p.peek()
	if !ok {
		return nil
	}
	if tok.kind == tkName && strings.EqualFold(tok.text, "not") || isSign(tok) {
		p.pos++
		operand := p.unary()
		if operand == nil {
			return nil
		}
		return &Expr{Kind: UnaryExpr, Text: tok.text, X: operand}
	}
	return p.postfix()
}

// postfix parses one operand followed by its postfix extensions:
// attribute access, indexed access, and calls.
func (p *exprParser) postfix() *Expr {
	e := p.primary()
	if e == nil {
		return nil
	}
	for {
		tok, ok := p.peek()
		if !ok || tok.kind != tkPunct {
			return e
		}
		switch tok.text {
		case ".":
			p.pos++
			next, ok := p.peek()
			if !ok || next.kind != tkName {
				return nil
			}
			p.pos++
			e = &Expr{Kind: AttrExpr, Text: next.text, X: e}
		case "[":
			p.pos++
			index := p.expr()
			if index == nil {
				return nil
			}
			if next, ok := p.peek(); !ok || next.text != "]" {
				p.fail("unclosed group")
				return nil
			}
			p.pos++
			e = &Expr{Kind: IndexExpr, X: e, Y: index}
		case "(":
			p.pos++
			args, ok := p.callArgs()
			if !ok {
				return nil
			}
			e = &Expr{Kind: CallExpr, X: e, Args: args}
		default:
			return e
		}
	}
}

// callArgs parses a parenthesized argument list: expressions separated
// at the list's commas; commas inside nested groups or quoted strings
// belong to the inner expression.
func (p *exprParser) callArgs() (args []*Expr, ok bool) {
	if next, ok := p.peek(); ok && next.text == ")" {
		p.pos++
		return nil, true
	}
	for {
		arg := p.expr()
		if arg == nil {
			return nil, false
		}
		args = append(args, arg)
		next, ok := p.peek()
		if !ok {
			p.fail("unclosed group")
			return nil, false
		}
		switch next.text {
		case ",":
			p.pos++
		case ")":
			p.pos++
			return args, true
		default:
			return nil, false
		}
	}
}

// primary parses one operand: a number, string, Boolean, or name
// literal, or a parenthesized group.
func (p *exprParser) primary() *Expr {
	tok, ok := p.peek()
	if !ok {
		return nil
	}
	switch tok.kind {
	case tkCaseTest:
		p.pos++
		return &Expr{Kind: CaseTestExpr}
	case tkNumber:
		p.pos++
		return &Expr{Kind: NumberExpr, Text: tok.text}
	case tkString:
		p.pos++
		return &Expr{Kind: StringExpr, Text: tok.text}
	case tkName:
		p.pos++
		if tok.text == "true" || tok.text == "false" {
			return &Expr{Kind: BooleanExpr, Text: tok.text}
		}
		return &Expr{Kind: NameExpr, Text: tok.text}
	case tkPunct:
		if number, ok := p.leadingDotNumber(); ok {
			p.pos += 2
			return &Expr{Kind: NumberExpr, Text: "." + number}
		}
		if tok.text == "(" {
			p.pos++
			inner := p.expr()
			if inner == nil {
				return nil
			}
			if next, ok := p.peek(); !ok || next.text != ")" {
				p.fail("unclosed group")
				return nil
			}
			p.pos++
			return &Expr{Kind: GroupExpr, X: inner}
		}
	}
	return nil
}

// leadingDotNumber reports a number written with its decimal point first,
// such as .5, where an operand starts: a . with a plain number glued after
// it. The model's number starts with a digit, so the parser reads this
// one only so that quirk 85 can name it, and only inside a longer
// expression. A spelling that is the whole of its slot, a group, a call
// argument, or an index, a leading minus included, stays a parse failure,
// as it was before the quirk had its own finding.
func (p *exprParser) leadingDotNumber() (string, bool) {
	if p.pos+1 >= len(p.tokens) {
		return "", false
	}
	dot, number := p.tokens[p.pos], p.tokens[p.pos+1]
	if dot.text != "." || number.kind != tkNumber || number.before != '.' {
		return "", false
	}
	opens := func(at int) bool {
		return at < 0 || p.tokens[at].kind == tkPunct && strings.Contains("([,", p.tokens[at].text)
	}
	before := p.pos - 1
	if before >= 0 && p.tokens[before].kind == tkOp && p.tokens[before].text == "-" && opens(before-1) {
		before--
	}
	after := p.pos + 2
	closes := after == len(p.tokens) || p.tokens[after].kind == tkPunct && strings.Contains(")],", p.tokens[after].text)
	if opens(before) && closes {
		return "", false
	}
	return number.text, true
}
