package syntax

import (
	"slices"
	"strings"
)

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

// The functions that open and close a function definition. Their names are
// matched exact-case.
const (
	FunctionStart = "defineFunctionStart"
	FunctionEnd   = "defineFunctionEnd"
)

// Calls reports whether the expression calls the named function anywhere,
// the callee matched exact-case. A nil expression calls nothing.
func (e *Expr) Calls(name string) bool {
	if e == nil {
		return false
	}
	if e.Kind == CallExpr && e.X.Kind == NameExpr && e.X.Text == name {
		return true
	}
	return e.X.Calls(name) || e.Y.Calls(name) ||
		slices.ContainsFunc(e.Args, func(arg *Expr) bool { return arg.Calls(name) })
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

	// wideNames lets an operand's name hold $, : and commas (see
	// punctuatedName). Only readsWithWideNames sets it.
	wideNames bool

	// inArgs reports that the expression being read is a call argument, so
	// a comma ends it. A group or an index inside the argument is one
	// expression of its own, and its commas are not the call's.
	inArgs bool
}

// nested reads one bracketed expression, with inArgs set for its extent.
func (p *exprParser) nested(inArgs bool) *Expr {
	outer := p.inArgs
	p.inArgs = inArgs
	e := p.expr()
	p.inArgs = outer
	return e
}

// readsWithWideNames reports whether tokens the expression parse rejected
// are one expression once a letter-led name may hold $, : or a comma, as in
// a$b, a:b and a,5: the reference reads the value stored under the whole
// name (docs/grammar.md, quirk 97). It gives a verdict and no tree. The slot
// keeps the masked scan and the advisory's per-stop note, so a line these
// names once failed draws no finding the failure used to hide.
func readsWithWideNames(tokens []token) bool {
	p := &exprParser{tokens: tokens, wideNames: true}
	return p.expr() != nil && p.pos == len(p.tokens)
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

// take moves past the next token and records its role.
func (p *exprParser) take(role Role) {
	p.tokens[p.pos].role = role
	p.pos++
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

// flatRole returns the role of a token isFlatOp accepts.
func flatRole(tok token) Role {
	switch {
	case tok.kind == tkName:
		return LogicalWordRole
	case tok.exponent != "":
		return ExponentSignRole
	}
	return OperatorRole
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
		p.take(SignRole)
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
		p.take(flatRole(tok))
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
		p.take(OperatorRole)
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
		p.take(OperatorRole)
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
		role := SignRole
		if tok.kind == tkName {
			role = NotRole
		}
		p.take(role)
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
			p.take(IndexOpenRole)
			index := p.nested(false)
			if index == nil {
				return nil
			}
			if next, ok := p.peek(); !ok || next.text != "]" {
				p.fail("unclosed group")
				return nil
			}
			p.take(IndexCloseRole)
			e = &Expr{Kind: IndexExpr, X: e, Y: index}
		case "(":
			p.take(CallOpenRole)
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
		p.take(CallCloseRole)
		return nil, true
	}
	for {
		arg := p.nested(true)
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
			p.take(CallCommaRole)
		case ")":
			p.take(CallCloseRole)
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
		if p.wideNames && !p.punctuatedName(tok) {
			return nil
		}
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
			p.take(GroupOpenRole)
			inner := p.nested(false)
			if inner == nil {
				return nil
			}
			if next, ok := p.peek(); !ok || next.text != ")" {
				p.fail("unclosed group")
				return nil
			}
			p.take(GroupCloseRole)
			return &Expr{Kind: GroupExpr, X: inner}
		}
	}
	return nil
}

// IsLogicalWord reports the text and, or or not, in any case.
func IsLogicalWord(text string) bool {
	switch strings.ToLower(text) {
	case "and", "or", "not":
		return true
	}
	return false
}

// punctuatedName moves past the rest of a name that holds $, : or a comma,
// where tok is the letter-led token the name starts with. Each mark stands
// directly between two name characters, the only shape observed, and a comma
// that separates call arguments is no part of a name. It reports false for
// such a name written as a call's name, which no run has shown.
func (p *exprParser) punctuatedName(tok token) bool {
	if isDigit(tok.text[0]) {
		return true
	}
	if IsLogicalWord(tok.text) {
		return true
	}
	marks := "$:,"
	if p.inArgs {
		marks = "$:"
	}
	start, end := p.pos, tok.pos+len(tok.text)
	for p.pos+1 < len(p.tokens) {
		mark, next := p.tokens[p.pos], p.tokens[p.pos+1]
		if mark.pos != end || next.pos != end+1 || !strings.Contains(marks, mark.text) ||
			next.kind != tkName && next.kind != tkNumber || strings.Contains(next.text, ".") {
			break
		}
		p.pos += 2
		end = next.pos + len(next.text)
	}
	after, ok := p.peek()
	return p.pos == start || !ok || after.text != "("
}

// leadingDotNumber reports a number written with its decimal point first,
// such as .5, where an operand starts: a . with a plain number glued after
// it. The model's number starts with a digit, but the reference reads a
// spelling that is the whole of its slot as one number, and quirk 85 names
// one inside a longer expression, so the parser reads it in every slot.
func (p *exprParser) leadingDotNumber() (string, bool) {
	if p.pos+1 >= len(p.tokens) {
		return "", false
	}
	dot, number := p.tokens[p.pos], p.tokens[p.pos+1]
	if dot.text != "." || number.kind != tkNumber || number.before != '.' {
		return "", false
	}
	return number.text, true
}
