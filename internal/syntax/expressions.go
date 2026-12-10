package syntax

import "strings"

// isExpression reports whether the tokens form a well-formed expression
// under the PCM operator inventory: unary not and -, postfix calls,
// indexing, and attribute access, and the binary operators + - * / **
// < > == <> >= <= and or, all one flat tier read left to right.
func isExpression(tokens []token) bool {
	p := &exprParser{tokens: tokens}
	return p.expr() && p.pos == len(p.tokens)
}

type exprParser struct {
	tokens []token
	pos    int
}

func (p *exprParser) peek() (token, bool) {
	if p.pos >= len(p.tokens) {
		return token{}, false
	}
	return p.tokens[p.pos], true
}

// isBinOp reports whether the token joins two operands: the operator
// inventory's binary tokens, or the folded logical words and / or.
func isBinOp(tok token) bool {
	if tok.kind == tkOp {
		switch tok.text {
		case "+", "-", "*", "/", "**", "<", ">", "==", "<>", ">=", "<=":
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

func (p *exprParser) expr() bool {
	if !p.unary() {
		return false
	}
	for {
		tok, ok := p.peek()
		if !ok {
			return true
		}
		if !isBinOp(tok) {
			return true
		}
		p.pos++
		if !p.unary() {
			return false
		}
	}
}

func (p *exprParser) unary() bool {
	tok, ok := p.peek()
	if !ok {
		return false
	}
	if tok.kind == tkName && strings.EqualFold(tok.text, "not") {
		p.pos++
		return p.unary()
	}
	if tok.kind == tkOp && tok.text == "-" {
		p.pos++
		return p.unary()
	}
	return p.postfix()
}

func (p *exprParser) postfix() bool {
	if !p.primary() {
		return false
	}
	for {
		tok, ok := p.peek()
		if !ok || tok.kind != tkPunct {
			return true
		}
		switch tok.text {
		case ".":
			p.pos++
			if next, ok := p.peek(); !ok || next.kind != tkName {
				return false
			}
			p.pos++
		case "[":
			p.pos++
			if !p.expr() {
				return false
			}
			if next, ok := p.peek(); !ok || next.text != "]" {
				return false
			}
			p.pos++
		case "(":
			p.pos++
			if next, ok := p.peek(); ok && next.text == ")" {
				p.pos++
				continue
			}
			for {
				if !p.expr() {
					return false
				}
				next, ok := p.peek()
				if !ok {
					return false
				}
				if next.text == "," {
					p.pos++
					continue
				}
				if next.text == ")" {
					p.pos++
					break
				}
				return false
			}
		default:
			return true
		}
	}
}

func (p *exprParser) primary() bool {
	tok, ok := p.peek()
	if !ok {
		return false
	}
	switch tok.kind {
	case tkNumber, tkString, tkName:
		p.pos++
		return true
	case tkPunct:
		if tok.text == "(" {
			p.pos++
			if !p.expr() {
				return false
			}
			if next, ok := p.peek(); !ok || next.text != ")" {
				return false
			}
			p.pos++
			return true
		}
	}
	return false
}
