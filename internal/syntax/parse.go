package syntax

import (
	"fmt"
	"strings"
)

// parser carries the open-block stack while statements are classified.
type parser struct {
	tree  *Tree
	stack []frame
}

// frame is one open block. body points at the slice new statements are
// appended to; it moves to the else body when an if's else line arrives.
type frame struct {
	stmt        *Stmt
	kind        Kind // if, for, repeat, selectCase, case
	body        *[]*Stmt
	sawElse     bool
	sawCaseElse bool
}

func (p *parser) top() *frame {
	if len(p.stack) == 0 {
		return nil
	}
	return &p.stack[len(p.stack)-1]
}

func (p *parser) append(stmt *Stmt) {
	if top := p.top(); top == nil {
		p.tree.Stmts = append(p.tree.Stmts, stmt)
	} else {
		*top.body = append(*top.body, stmt)
	}
}

// isOpen reports whether a block of the kind is open anywhere on the stack.
func (p *parser) isOpen(kind Kind) bool {
	for _, f := range p.stack {
		if f.kind == kind {
			return true
		}
	}
	return false
}

// leadsWithLoneEquals reports whether the text after a leading word starts
// with an = that is the assignment operator, not the start of ==.
func leadsWithLoneEquals(rest string) bool {
	return strings.HasPrefix(rest, "=") && !strings.HasPrefix(rest, "==")
}

// open appends a block opener and pushes its frame.
func (p *parser) open(stmt *Stmt, kind Kind) {
	p.append(stmt)
	p.stack = append(p.stack, frame{stmt: stmt, kind: kind, body: &stmt.Body})
}

// line recognizes one statement in context. Keyword forms are matched on
// the line's first word (case-folded, followed by a space or the end of
// the line); everything else is a command line: an assignment or an
// expression.
func (p *parser) line(stmt *Stmt, tokens []token, text string) {
	word, rest, isWord := leadingWord(text)
	if block, closing := ClosingWordBlock(word); isWord && closing && leadsWithLoneEquals(rest) && !p.isOpen(block) {
		// A closing word assigned outside its own block is a name: the
		// keyword reading belongs to the block's extent, not the word.
		isWord = false
	}
	if isWord {
		switch word {
		case "if":
			p.openIf(stmt, rest)
			return
		case "for":
			p.openFor(stmt, rest)
			return
		case "repeat":
			p.openRepeat(stmt, rest)
			return
		case "selectcase":
			p.openSelect(stmt, rest)
			return
		case "goto":
			classifyGoto(stmt, rest)
			p.append(stmt)
			return
		case "elseif":
			stmt.Kind = Expression
			stmt.addDiag("elseif is not supported; nest an if inside else")
			p.append(stmt)
			return
		case "else":
			p.elseLine(stmt, rest)
			return
		case "endif":
			trailingText(stmt, rest, "endif")
			p.closeBlock(stmt, If, "endif", EndIf)
			return
		case "next":
			p.nextLine(stmt, rest)
			return
		case "until":
			p.untilLine(stmt, rest)
			return
		case "endselect":
			trailingText(stmt, rest, "endSelect")
			p.closeBlock(stmt, SelectCase, "endSelect", EndSelect)
			return
		case "case":
			p.caseLine(stmt, rest, Case)
			return
		case "caseelse":
			p.caseLine(stmt, rest, CaseElse)
			return
		}
	}
	classifyLabelOrCommand(stmt, tokens, text)
	if top := p.top(); top != nil && top.kind == SelectCase {
		stmt.addDiag("statement outside a case branch")
	}
	p.append(stmt)
}

// finish reports every block still open at the end of the source. Case
// branches report through their selection.
func (p *parser) finish() {
	for _, f := range p.stack {
		form, ok := BlockForms[f.kind]
		if !ok {
			continue
		}
		f.stmt.addDiag(fmt.Sprintf("missing %s for the %s at line %d", string(form.Closer), form.Name, f.stmt.Line))
	}
}

func (p *parser) openIf(stmt *Stmt, rest string) {
	stmt.Kind = If
	cond := rest
	if idx := strings.Index(rest, "then"); idx >= 0 {
		cond = rest[:idx]
	}
	stmt.Condition = strings.TrimSpace(cond)
	if stmt.Condition == "" {
		stmt.addDiag("empty condition")
	}
	p.open(stmt, If)
}

func (p *parser) openFor(stmt *Stmt, rest string) {
	stmt.Kind = For
	toIdx := strings.Index(strings.ToLower(rest), "to")
	if toIdx < 0 {
		stmt.addDiag("malformed for header")
		stmt.HeaderFailed = true
		p.open(stmt, For)
		return
	}
	left, right := rest[:toIdx], rest[toIdx+2:]
	eqIdx := strings.Index(left, "=")
	if eqIdx < 0 {
		stmt.addDiag("malformed for header")
		stmt.HeaderFailed = true
		p.open(stmt, For)
		return
	}
	stmt.Index = strings.TrimSpace(left[:eqIdx])
	stmt.Start = strings.TrimSpace(left[eqIdx+1:])
	if stepIdx := strings.Index(strings.ToLower(right), "step"); stepIdx >= 0 {
		stmt.End = strings.TrimSpace(right[:stepIdx])
		stmt.Step = strings.TrimSpace(right[stepIdx+4:])
		stmt.HasStep = true
	} else {
		stmt.End = strings.TrimSpace(right)
	}
	if !validTargetName(token{tkName, stmt.Index}) || !isForPart(stmt.Start) || !isForPart(stmt.End) ||
		(stmt.HasStep && !isForPart(stmt.Step)) {
		stmt.addDiag("malformed for header")
		stmt.HeaderFailed = true
	}
	p.open(stmt, For)
}

// isForPart reports whether one for-header part (start, end, or step) is
// a well-formed expression; an empty part is malformed. The substring
// split has already mangled parts holding a to or step of their own, so
// the check records the degradation quirk 20 decides.
func isForPart(text string) bool {
	if text == "" {
		return false
	}
	tokens, _ := lexLine(text)
	expr, _ := parseExpr(tokens)
	return expr != nil
}

func (p *parser) openRepeat(stmt *Stmt, rest string) {
	stmt.Kind = Repeat
	if idx := indexWordFolded(rest, "until"); idx >= 0 {
		body := strings.TrimSpace(rest[:idx])
		stmt.Condition = strings.TrimSpace(rest[idx+len("until"):])
		if body == "" {
			stmt.addDiag("repeat without a body")
		} else {
			stmt.Body = append(stmt.Body, p.inlineStatement(stmt.Line, body))
		}
		p.append(stmt)
		return
	}
	if rest != "" {
		stmt.addDiag("malformed repeat header")
	}
	p.open(stmt, Repeat)
}

// inlineStatement classifies a statement written inside another line, as
// an inline repeat's body is.
func (p *parser) inlineStatement(line int, text string) *Stmt {
	stmt := &Stmt{Kind: Expression, Line: line, Text: text}
	tokens, unterminated := lexLine(text)
	if unterminated {
		stmt.addDiag("unterminated string literal")
		return stmt
	}
	classifyCommand(stmt, tokens)
	return stmt
}

func (p *parser) openSelect(stmt *Stmt, rest string) {
	stmt.Kind = SelectCase
	stmt.Condition = strings.TrimSpace(rest)
	if stmt.Condition == "" {
		stmt.addDiag("selectCase without a test expression")
	}
	p.open(stmt, SelectCase)
}

func (p *parser) elseLine(stmt *Stmt, rest string) {
	stmt.Kind = Else
	trailingText(stmt, rest, "else")
	top := p.top()
	if top == nil || top.kind != If {
		stmt.addDiag("else with no open if")
		p.append(stmt)
		return
	}
	if top.sawElse {
		stmt.addDiag(fmt.Sprintf("second else for the if at line %d", top.stmt.Line))
		p.append(stmt)
		return
	}
	p.append(stmt)
	top.body = &top.stmt.ElseBody
	top.sawElse = true
}

func (p *parser) nextLine(stmt *Stmt, rest string) {
	stmt.Kind = Next
	tail := strings.TrimSpace(rest)
	if tail != "" {
		stmt.Index = tail
		tokens, _ := lexLine(tail)
		if len(tokens) != 1 || tokens[0].kind != tkName || !validTargetName(tokens[0]) {
			stmt.addDiag("malformed next closer")
		}
	} else if top := p.top(); top != nil && top.kind == For {
		stmt.addDiag("next without an index name")
	}
	p.closeBlock(stmt, For, "next", Next)
}

func (p *parser) untilLine(stmt *Stmt, rest string) {
	stmt.Kind = Until
	stmt.Condition = strings.TrimSpace(rest)
	if stmt.Condition == "" {
		stmt.addDiag("until without a condition")
	}
	p.closeBlock(stmt, Repeat, "until", Until)
}

func (p *parser) caseLine(stmt *Stmt, rest string, kind Kind) {
	stmt.Kind = kind
	top := p.top()
	if top != nil && top.kind == Case {
		p.stack = p.stack[:len(p.stack)-1]
		top = p.top()
	}
	if top == nil || top.kind != SelectCase {
		stmt.addDiag(BlockName(kind) + " with no open selectCase")
		p.append(stmt)
		return
	}
	if top.sawCaseElse {
		// Quirk 11: a branch after the default can never run.
		stmt.addDiag(BlockName(kind) + " after caseElse")
	}
	if kind == Case {
		stmt.Matches = splitMatches(rest)
		if len(stmt.Matches) == 0 {
			stmt.addDiag("case without a match list")
		}
	} else {
		if rest != "" {
			stmt.addDiag("malformed caseElse")
		}
		top.sawCaseElse = true
	}
	top.stmt.Body = append(top.stmt.Body, stmt)
	p.stack = append(p.stack, frame{stmt: stmt, kind: Case, body: &stmt.Body})
}

// trailingText reports text after a keyword whose documented form stands
// alone: the closer keywords carry nothing. Mis-shaped input is reported,
// never silently dropped.
func trailingText(stmt *Stmt, rest string, kw string) {
	if rest != "" {
		stmt.addDiag(kw + " with trailing text")
	}
}

// closeBlock appends a block closer and pops the block it closes. Case
// branches are transparent to it: they end where the selection moves on,
// so a closer judges against the selection itself.
func (p *parser) closeBlock(stmt *Stmt, want Kind, kw string, closer Kind) {
	stmt.Kind = closer
	top := p.top()
	for top != nil && top.kind == Case && want != Case {
		p.stack = p.stack[:len(p.stack)-1]
		top = p.top()
	}
	if top == nil {
		// A bare `next` closing nothing is quirk 10's recorded silence;
		// every other stray closer is quirk 17's error.
		if !(kw == "next" && stmt.Index == "") {
			stmt.addDiag(kw + " closes no open block")
		}
		p.append(stmt)
		return
	}
	if top.kind != want {
		stmt.addDiag(fmt.Sprintf("%s closes the %s at line %d", kw, BlockName(top.kind), top.stmt.Line))
	}
	p.append(stmt)
	if want == SelectCase {
		hasCase := false
		for _, child := range top.stmt.Body {
			if child.Kind == Case {
				hasCase = true
				break
			}
		}
		if !hasCase {
			top.stmt.addDiag("selectCase without a case")
		}
	}
	p.stack = p.stack[:len(p.stack)-1]
}

// indexWordFolded finds word as a whole word, case-folded, in text, and
// returns its offset, or -1.
func indexWordFolded(text, word string) int {
	lower := strings.ToLower(text)
	for i := 0; i+len(word) <= len(lower); i++ {
		if lower[i:i+len(word)] != word {
			continue
		}
		if i > 0 && lower[i-1] != ' ' && lower[i-1] != '\t' {
			continue
		}
		if j := i + len(word); j < len(lower) && lower[j] != ' ' && lower[j] != '\t' {
			continue
		}
		return i
	}
	return -1
}

// splitMatches splits a case match list at commas outside quoted strings.
func splitMatches(text string) []string {
	var parts []string
	inString := false
	start := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '"' {
			if inString && i+1 < len(text) && text[i+1] == '"' {
				i++
				continue
			}
			inString = !inString
		} else if c == ',' && !inString {
			if part := strings.TrimSpace(text[start:i]); part != "" {
				parts = append(parts, part)
			}
			start = i + 1
		}
	}
	if part := strings.TrimSpace(text[start:]); part != "" {
		parts = append(parts, part)
	}
	return parts
}
