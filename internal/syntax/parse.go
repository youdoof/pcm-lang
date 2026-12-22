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
	written := text
	if i := strings.IndexAny(text, " \t"); i >= 0 {
		written = text[:i]
	}
	if isWord && word != "if" && !ReadsAsKeyword(written) {
		// A miscased else or endif is no branch or closing word: the line
		// is a command line (SRC-CLS-26).
		isWord = false
		if !leadsWithLoneEquals(rest) {
			stmt.Miscased = written
		}
	}
	if block, closing := ClosingWordBlock(word); isWord && closing && leadsWithLoneEquals(rest) && !p.isOpen(block) {
		// A closing word assigned outside its own block is a name: the
		// keyword reading belongs to the block's extent, not the word.
		isWord = false
	}
	if isWord {
		switch word {
		case "if":
			p.openIf(stmt, rest)
			if written != word {
				// Classification folds the opener, but only a lower-case
				// if pairs: a miscased opener never reaches an endif, so it
				// opens no frame and the lines after it stay where they are.
				stmt.Miscased = written
				stmt.addDiag("missing endif for the miscased if at line " + fmt.Sprint(stmt.Line))
				p.append(stmt)
				return
			}
			p.open(stmt, If)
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
	cond, after := rest, ""
	if idx := strings.Index(rest, "then"); idx >= 0 {
		cond, after = rest[:idx], strings.TrimSpace(rest[idx+len("then"):])
	}
	stmt.Condition = strings.TrimSpace(cond)
	if stmt.Condition == "" {
		stmt.addDiag("empty condition")
	} else if after == "" {
		stmt.CondExpr = parseSlot(stmt.Condition)
		stmt.CondFailed = stmt.CondExpr == nil && !slotReadsWithWideNames(stmt.Condition)
	}
}

func (p *parser) openFor(stmt *Stmt, rest string) {
	stmt.Kind = For
	stmt.ForFault = splitForHeader(stmt, rest)
	if stmt.ForFault != ForSound {
		stmt.addDiag("malformed for header")
		stmt.HeaderFailed = true
	}
	p.open(stmt, For)
}

// splitForHeader cuts a for header (the text after the keyword) into its
// fields the way the reference does (see ForFault), fills the statement's
// field text and trees, and returns the header's verdict. A step written
// before the first to leaves no end value.
func splitForHeader(stmt *Stmt, rest string) ForFault {
	lower := strings.ToLower(rest)
	toIdx := strings.Index(lower, "to")
	if toIdx < 0 {
		return ForNoTo
	}
	startField := rest[:toIdx]
	if eqIdx := strings.Index(startField, "="); eqIdx >= 0 {
		stmt.Index = strings.TrimSpace(startField[:eqIdx])
		stmt.Start = strings.TrimSpace(startField[eqIdx+1:])
	} else {
		stmt.Start = strings.TrimSpace(startField)
	}
	stepIdx := strings.Index(lower, "step")
	switch {
	case stepIdx > toIdx:
		stmt.End = strings.TrimSpace(rest[toIdx+2 : stepIdx])
	case stepIdx < 0:
		stmt.End = strings.TrimSpace(rest[toIdx+2:])
	}
	if stepIdx >= 0 {
		stmt.Step = strings.TrimSpace(rest[stepIdx+4:])
		stmt.HasStep = true
	}
	stmt.StartExpr, stmt.EndExpr = parseSlot(stmt.Start), parseSlot(stmt.End)
	if stmt.HasStep {
		stmt.StepExpr = parseSlot(stmt.Step)
	}
	switch {
	case !strings.Contains(startField, "=") || !validTargetName(token{kind: tkName, text: stmt.Index}):
		return ForNoIndex
	case stmt.StartExpr == nil && !slotReadsWithWideNames(stmt.Start):
		return ForStartFailed
	case stmt.EndExpr == nil && !slotReadsWithWideNames(stmt.End):
		return ForEndFailed
	case stmt.HasStep && stmt.StepExpr == nil && !slotReadsWithWideNames(stmt.Step):
		return ForStepFailed
	case stmt.StartExpr == nil || stmt.EndExpr == nil || stmt.HasStep && stmt.StepExpr == nil:
		return ForWideName
	}
	return ForSound
}

// parseSlot parses one header slot's text into an expression tree, or nil
// when the text is empty, ends inside a string, or is not one well-formed
// expression.
func parseSlot(text string) *Expr {
	tokens, unterminated := lexLine(text)
	if unterminated || len(tokens) == 0 {
		return nil
	}
	expr, _ := parseExpr(tokens)
	return expr
}

// slotReadsWithWideNames is readsWithWideNames for one header slot's text.
func slotReadsWithWideNames(text string) bool {
	tokens, unterminated := lexLine(text)
	return !unterminated && readsWithWideNames(tokens)
}

func (p *parser) openRepeat(stmt *Stmt, rest string) {
	stmt.Kind = Repeat
	// There is no one-line form: the closer is found only at the start of
	// a later line, so an until written on the opener's own line closes
	// nothing. The whole tail, until included, is dropped text, and the
	// body is the following lines (docs/grammar.md, the repeat contract).
	if rest != "" {
		stmt.addDiag("malformed repeat header")
	}
	p.open(stmt, Repeat)
}

func (p *parser) openSelect(stmt *Stmt, rest string) {
	stmt.Kind = SelectCase
	stmt.Condition = strings.TrimSpace(rest)
	if stmt.Condition == "" {
		stmt.addDiag("selectCase without a test expression")
	}
	stmt.CondExpr = parseSlot(stmt.Condition)
	stmt.CondFailed = stmt.Condition != "" && stmt.CondExpr == nil && !slotReadsWithWideNames(stmt.Condition)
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
	if !p.isOpen(For) {
		// Quirk 10: with no for open, next is no statement word, so the
		// line closes nothing and leaves the blocks around it open.
		stmt.Index = tail
		stmt.ClosesNothing = true
		stmt.addDiag("next closes no open for")
		p.append(stmt)
		return
	}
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
	stmt.CondExpr = parseSlot(stmt.Condition)
	stmt.CondFailed = stmt.Condition != "" && stmt.CondExpr == nil && !slotReadsWithWideNames(stmt.Condition)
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
		for _, match := range stmt.Matches {
			stmt.Parts = append(stmt.Parts, parseCasePart(match))
		}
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
		// Quirk 17: a stray closer. A next never gets here: nextLine
		// handles the case with no for open.
		stmt.addDiag(kw + " closes no open block")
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
