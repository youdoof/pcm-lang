package syntax

import "strings"

// leadingWord cuts the case-folded first word off the line when it is
// followed by a space or ends the line. if( starts no keyword; if does.
func leadingWord(text string) (word string, rest string, ok bool) {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == ' ' || c == '\t' {
			return strings.ToLower(text[:i]), strings.TrimSpace(text[i+1:]), true
		}
		if !isNameChar(c) {
			return "", "", false
		}
	}
	if text != "" {
		return strings.ToLower(text), "", true
	}
	return "", "", false
}

func classifyGoto(stmt *Stmt, rest slot) {
	stmt.Kind = Goto
	switch tokens := scriptTokens(rest.text); len(tokens) {
	case 0:
		stmt.addDiag("goto without a target")
	case 1:
		// Exactly one destination token: a label's text, never evaluated.
		stmt.Label = tokens[0]
		stmt.addWord(rest, stmt.Label)
	default:
		stmt.addDiag("malformed goto target")
	}
}

// scriptTokens splits text the way the reference's script scanner does:
// any character at or below a space separates tokens, and nothing else
// does, so a quote, bracket or operator stays inside its token.
func scriptTokens(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r <= ' ' })
}

// classifyLabelOrCommand recognizes the reference's two label forms and
// otherwise treats the line as a command: an assignment or an expression.
// A numbered label is one blank-free token starting with a digit, whatever
// follows, kept whole. A named label is one word before the line's only
// colon, its last character, with no ( before it; the colon and any blank
// before it are dropped.
func classifyLabelOrCommand(stmt *Stmt, tokens []token, text string) {
	if label, ok := labelText(text); ok {
		stmt.Kind = Label
		stmt.Label = label
		line := slot{text: text}
		stmt.addWord(line, label)
		if len(text) > len(label) {
			stmt.addTokens(line.token(len(text)-1, len(text), ""))
		}
		return
	}
	classifyCommand(stmt, tokens, text)
}

// labelText returns a line's label text when the line is a jump label.
func labelText(text string) (string, bool) {
	if isDigit(text[0]) && len(scriptTokens(text)) == 1 {
		return text, true
	}
	word, final := strings.CutSuffix(text, ":")
	if !final || strings.ContainsAny(word, ":(") {
		return "", false
	}
	words := scriptTokens(word)
	if len(words) != 1 {
		return "", false
	}
	// The reference's scanner recognizes the repeat and selectCase openers
	// by prefix before it looks for a label.
	if lower := strings.ToLower(words[0]); strings.HasPrefix(lower, "repeat") || strings.HasPrefix(lower, "selectcase") {
		return "", false
	}
	return words[0], true
}

// classifyCommand splits a command line into an assignment and an
// expression. An assignment is one target name, optionally indexed, then
// a lone = operator, then at least one value token. Anything else with a
// lone = anywhere is a malformed assignment; the rest must form a valid
// expression.
func classifyCommand(stmt *Stmt, tokens []token, text string) {
	stmt.Kind = Expression
	var problem string
	tokens = splitGluedSign(tokens)
	stmt.tokens = tokens
	if splitAtFirstEquals(stmt, tokens, text) {
		return
	}
	if target, index, indexTokens, more, value, ok := leadingAssignment(tokens); ok {
		if loneEquals(value) >= 0 {
			stmt.Split = SplitChained
			_, after, _ := strings.Cut(text, "=")
			stmt.SplitText = strings.TrimSpace(after)
		}
		stmt.AssignmentShaped = true
		if !validTargetName(target) {
			stmt.addDiag("invalid assignment target")
			return
		}
		if len(value) == 0 {
			stmt.addDiag("malformed assignment")
			stmt.ValueFailed = true
			return
		}
		stmt.Kind = Assignment
		stmt.Target = target.text
		stmt.TargetIndex = index
		if len(indexTokens) > 0 {
			stmt.TargetIndexExpr, problem = parseExpr(indexTokens)
			if stmt.TargetIndexExpr == nil {
				stmt.addDiag(problem)
			}
		}
		for _, pair := range more {
			expr, problem := parseExpr(pair)
			if expr == nil {
				stmt.addDiag(problem)
			}
			stmt.TargetMoreIndexExprs = append(stmt.TargetMoreIndexExprs, expr)
		}
		stmt.Value, problem = parseExpr(value)
		if stmt.Value == nil {
			stmt.addDiag(problem)
			stmt.ValueFailed = !readsWithWideNames(value)
		}
		return
	}
	if eq := loneEquals(tokens); eq >= 0 {
		stmt.AssignmentShaped = true
		if eq > 0 && (tokens[eq-1].kind == tkName || tokens[eq-1].kind == tkNumber) {
			stmt.addDiag("invalid assignment target")
		} else {
			stmt.addDiag("malformed assignment")
		}
		return
	}
	stmt.Value, problem = parseExpr(tokens)
	if stmt.Value == nil {
		stmt.addDiag(problem)
		stmt.ValueFailed = !readsWithWideNames(tokens)
	}
}

// splitAtFirstEquals applies the first-= split for the shapes where it is
// not the plain assignment the line appears to spell, and reports whether
// it classified the line. The cut is the first = character, which the
// lexer always keeps inside one operator token; a quoted literal or an
// opening parenthesis before it makes the whole line one expression
// (Linter-only). Merged operator spellings other than ==, >=, and <= are
// left to the ordinary path, and a line that starts with its = has no
// target text to judge.
//
//   - a quote or ( before a lone =: one expression, nothing assigned;
//   - == : an assignment to the text before it, the value starting with =;
//   - >= or <= : the target text ends with > or <, so it is no name.
func splitAtFirstEquals(stmt *Stmt, tokens []token, text string) bool {
	at, guarded := -1, false
	for i, tok := range tokens {
		if tok.kind == tkOp && strings.Contains(tok.text, "=") {
			at = i
			break
		}
		if tok.kind == tkString || tok.text == "(" {
			guarded = true
		}
	}
	if at <= 0 {
		return false
	}
	switch op := tokens[at].text; {
	case guarded:
		if op != "=" {
			return false // a comparison expression, judged as one
		}
		stmt.Split = SplitGuarded
		stmt.AssignmentShaped = true
		stmt.addDiag("a quote or ( before the = makes the line one expression")
		return true
	case op == "==":
		stmt.Split = SplitComparison
		stmt.SplitText = textBeforeEquals(text)
		stmt.AssignmentShaped = true
		probe := append(append([]token{}, tokens[:at]...), token{kind: tkOp, text: "="}, token{kind: tkName, text: "v"})
		target, index, indexTokens, more, _, ok := leadingAssignment(probe)
		if !ok || len(more) > 0 || !validTargetName(target) {
			stmt.addDiag("invalid assignment target")
			return true
		}
		stmt.Kind = Assignment
		stmt.Target = target.text
		stmt.TargetIndex = index
		if len(indexTokens) > 0 {
			var problem string
			if stmt.TargetIndexExpr, problem = parseExpr(indexTokens); stmt.TargetIndexExpr == nil {
				stmt.addDiag(problem)
			}
		}
		stmt.addDiag("the value after the first = starts with =")
		stmt.ValueFailed = true
		return true
	case op == ">=" || op == "<=":
		stmt.Split = SplitOrdering
		stmt.SplitText = textBeforeEquals(text)
		stmt.AssignmentShaped = true
		stmt.addDiag("invalid assignment target")
		return true
	}
	return false
}

// splitGluedSign cuts a sign glued to the line's first = back off it. The
// first-= split comes before any operator is read, so in a =-1 the value is
// -1 and the line is the plain assignment a = -1 (Linter-only). The lexer
// merges at most two operator characters, so the glued forms are exactly =-
// and =+; a =+1 reads as a = +1, and the value slot judges the leading plus.
// A quote or ( before the = leaves the tokens alone: that line is one
// expression, judged as written.
func splitGluedSign(tokens []token) []token {
	for i, tok := range tokens {
		if tok.kind == tkString || tok.text == "(" {
			return tokens
		}
		if tok.kind != tkOp || !strings.Contains(tok.text, "=") {
			continue
		}
		if i == 0 || (tok.text != "=-" && tok.text != "=+") {
			return tokens
		}
		out := make([]token, 0, len(tokens)+1)
		out = append(out, tokens[:i]...)
		out = append(out, token{kind: tkOp, text: "=", pos: tok.pos}, token{kind: tkOp, text: tok.text[1:], pos: tok.pos + 1})
		return append(out, tokens[i+1:]...)
	}
	return tokens
}

// textBeforeEquals returns the trimmed text before the line's first =
// character: the target text of the first-= split as written. It is called
// only on a line with no quote before that =, so the = is code.
func textBeforeEquals(text string) string {
	before, _, _ := strings.Cut(text, "=")
	return strings.TrimSpace(before)
}

// leadingAssignment matches [name ([ index ])...] [=] and returns the
// target token, the first bracket index text and tokens, the tokens of each
// later bracket pair (more), and the value tokens (possibly empty). A later
// pair is no second dimension (quirk 82); it is matched only so the target
// can be read and the finding can name it.
func leadingAssignment(tokens []token) (target token, index string, indexTokens []token, more [][]token, value []token, ok bool) {
	if len(tokens) < 2 || tokens[0].kind != tkName {
		return token{}, "", nil, nil, nil, false
	}
	rest := tokens[1:]
	for len(rest) > 0 && rest[0].text == "[" {
		closeAt := bracketClose(rest)
		if closeAt < 2 {
			return token{}, "", nil, nil, nil, false
		}
		rest[0].role, rest[closeAt].role = IndexOpenRole, IndexCloseRole
		if indexTokens == nil {
			index = exprText(rest[1:closeAt])
			indexTokens = rest[1:closeAt]
		} else {
			more = append(more, rest[1:closeAt])
		}
		rest = rest[closeAt+1:]
	}
	if len(rest) == 0 || rest[0].kind != tkOp || rest[0].text != "=" {
		return token{}, "", nil, nil, nil, false
	}
	rest[0].role = AssignmentRole
	return tokens[0], index, indexTokens, more, rest[1:], true
}

// bracketClose returns the position of the ] that closes the [ the tokens
// start with, or -1 when it never closes.
func bracketClose(tokens []token) int {
	depth := 0
	for i, tok := range tokens {
		if tok.text == "[" {
			depth++
		} else if tok.text == "]" {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// exprText renders a token slice back to text with single spaces, for
// header parts and index expressions kept as written.
func exprText(tokens []token) string {
	parts := make([]string, len(tokens))
	for i, tok := range tokens {
		parts[i] = tok.text
	}
	return strings.Join(parts, " ")
}

// validTargetName checks one assignment target name: letters, digits, and
// underscores, not starting with a digit.
func validTargetName(target token) bool {
	if target.kind != tkName || target.text == "" {
		return false
	}
	for i := 0; i < len(target.text); i++ {
		c := target.text[i]
		if !isNameChar(c) {
			return false
		}
		if i == 0 && isDigit(c) {
			return false
		}
	}
	return true
}

// loneEquals returns the index of a lone = operator token (one that is
// not part of ==, <=, >=, or <>), or -1.
func loneEquals(tokens []token) int {
	for i, tok := range tokens {
		if tok.kind == tkOp && tok.text == "=" {
			return i
		}
	}
	return -1
}
