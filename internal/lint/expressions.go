package lint

import (
	"math/big"
	"regexp"
	"strings"
	"unicode"
)

var expressionToken = regexp.MustCompile(`^(?:` +
	`([\pL_][\pL\pN_]*)|` + // name
	`("(?:[^"]|"")*"|(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eEdD]-?[0-9]+)?)|` + // literal
	`\*\*|<>|<=|>=|==|[-+*/=<>(),\[\]])`)

type expressionParser struct {
	remaining    string
	token        string
	isName       bool
	isLiteral    bool
	reads        []string // reads reached before any opaque call
	indexedReads []string // indexed reads with expression indexes, reached before any opaque call
	opaque       bool
	depth        int
}

func newExpressionParser(text string) *expressionParser {
	p := &expressionParser{remaining: text}
	p.advance()
	return p
}

func (p *expressionParser) advance() {
	p.remaining = strings.TrimLeftFunc(p.remaining, unicode.IsSpace)
	p.isName, p.isLiteral = false, false
	matches := expressionToken.FindStringSubmatch(p.remaining)
	if matches == nil {
		// Leave unrecognized input distinguishable from a completed expression.
		p.token = p.remaining
		return
	}
	p.token = matches[0]
	p.isName, p.isLiteral = matches[1] != "", matches[2] != ""
	p.remaining = p.remaining[len(p.token):]
}

func (p *expressionParser) take(token string) bool {
	if p.token != token {
		return false
	}
	p.advance()
	return true
}

func (p *expressionParser) statement() (target string, valid bool) {
	if !p.isName {
		return "", false
	}
	name := p.token
	p.advance()
	if p.take("=") {
		return name, p.expression() && p.token == ""
	}
	if p.token == "[" {
		// An expression index cannot be resolved to a key, so the write
		// registers no assignment; its index reads are still checked.
		text, literal, ok := p.bracketIndex(name)
		if !literal {
			text = ""
		}
		return text, ok && p.take("=") && p.expression() && p.token == ""
	}
	return "", p.call(name) && p.token == ""
}

func (p *expressionParser) condition() (guaranteedBoolean, valid bool) {
	if !p.take("if") {
		return false, false
	}
	guaranteedBoolean = p.numericComparison()
	valid = p.expression() && p.take("then") && p.token == ""
	return guaranteedBoolean, valid
}

func (p expressionParser) numericComparison() bool {
	// Prove only a comparison of two numeric literals, without evaluating it.
	leftGroups := p.takeOpeningGroups()
	leftSigned := leftGroups > 0 && p.takeSign()
	if !p.takeNumericLiteral() {
		return false
	}
	// Groups still open at the comparison enclose the whole expression. A
	// signed operand needs its own group to keep the sign with the literal.
	comparisonGroups := leftGroups
	for comparisonGroups > 0 && p.take(")") {
		comparisonGroups--
	}
	if leftSigned && leftGroups == comparisonGroups {
		return false
	}
	if !isComparisonOperator(p.token) {
		return false
	}
	p.advance()
	rightGroups := p.takeOpeningGroups()
	if rightGroups > 0 {
		p.takeSign()
	}
	if !p.takeNumericLiteral() {
		return false
	}
	for range rightGroups + comparisonGroups {
		if !p.take(")") {
			return false
		}
	}
	return p.token == "then"
}

func (p *expressionParser) takeOpeningGroups() int {
	var groups int
	for p.take("(") {
		groups++
	}
	return groups
}

func (p *expressionParser) takeSign() bool {
	return p.take("+") || p.take("-")
}

func (p *expressionParser) takeNumericLiteral() bool {
	if !p.isLiteral || strings.HasPrefix(p.token, `"`) {
		return false
	}
	p.advance()
	return true
}

func (p *expressionParser) expression() bool {
	// The advisory only needs operand order, independent of precedence.
	// Bound nesting so an unusually deep expression cannot exhaust the stack.
	if p.depth == 512 {
		return false
	}
	p.depth++
	defer func() { p.depth-- }()
	if !p.operand() {
		return false
	}
	for isBinaryOperator(p.token) {
		p.advance()
		if !p.operand() {
			return false
		}
	}
	return true
}

func isBinaryOperator(token string) bool {
	switch strings.ToLower(token) {
	case "+", "-", "*", "/", "**", "and", "or":
		return true
	}
	return isComparisonOperator(token)
}

func isComparisonOperator(token string) bool {
	switch token {
	case "<", ">", "<>", "==", ">=", "<=":
		return true
	}
	return false
}

func (p *expressionParser) operand() bool {
	if strings.EqualFold(p.token, "not") {
		p.advance()
	}
	p.takeSign()
	if p.take("(") {
		return p.expression() && p.take(")")
	}
	if p.isName {
		name := p.token
		p.advance()
		if p.token == "(" {
			return p.call(name)
		}
		if p.token == "[" {
			text, literal, ok := p.bracketIndex(name)
			if ok && !p.opaque {
				if literal {
					p.reads = append(p.reads, text)
				} else {
					p.indexedReads = append(p.indexedReads, text)
				}
			}
			return ok
		}
		if isBinaryOperator(name) || strings.EqualFold(name, "not") {
			return false
		}
		if !p.opaque {
			p.reads = append(p.reads, name)
		}
		return true
	}
	if p.isLiteral {
		p.advance()
		return true
	}
	return false
}

// bracketIndex parses the bracket group of an indexed access after the
// caller saw the base name and its opening bracket. It reports the access as
// written: the base name plus the bracket content, with its surrounding
// whitespace trimmed. A literal access results only from exactly one numeric
// literal inside the brackets, optionally negated — the only index form
// whose key an indexed write can register and a later read can match (see
// elementKey). ok reports whether the bracket group parsed.
func (p *expressionParser) bracketIndex(base string) (text string, literal, ok bool) {
	// The caller has already seen the opening bracket, which is still the
	// current token; advance past it before the index expression. The
	// current token then starts the bracket content as written.
	p.advance()
	start := p.token + p.remaining
	if !p.expression() || p.token != "]" {
		return "", false, false
	}
	index := strings.TrimSpace(start[:len(start)-len(p.token)-len(p.remaining)])
	p.advance() // consume the checked ]
	return base + "[" + index + "]", literalIndex.MatchString(index), true
}

// literalIndex matches bracket content that is one numeric literal of the
// advisory's token rules, optionally negated.
var literalIndex = regexp.MustCompile(`^-?\s*(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eEdD]-?[0-9]+)?$`)

// plainIndex matches a literal index with no exponent, splitting its sign,
// integer digits and fraction digits.
var plainIndex = regexp.MustCompile(`^(-?)\s*([0-9]*)(?:\.([0-9]*))?$`)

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

func (p *expressionParser) call(name string) bool {
	if !p.callArguments() {
		return false
	}
	// An unknown effect happens after the arguments. Keep parsing to ensure
	// the statement is valid, but no subsequent reads are reached on this path.
	p.opaque = p.opaque || name != "message"
	return true
}

func (p *expressionParser) callArguments() bool {
	if !p.take("(") {
		return false
	}
	if p.take(")") {
		return true
	}
	for p.expression() {
		if !p.take(",") {
			return p.take(")")
		}
	}
	return false
}
