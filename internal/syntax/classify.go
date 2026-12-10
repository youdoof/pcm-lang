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

func classifyGoto(stmt *Stmt, rest string) {
	stmt.Kind = Goto
	tokens, _ := lexLine(rest)
	switch {
	case len(tokens) == 0:
		stmt.addDiag("goto without a target")
	case len(tokens) == 1 && (tokens[0].kind == tkName || tokens[0].kind == tkNumber):
		// Exactly one destination token: a label's text, never evaluated.
		stmt.Label = tokens[0].text
	default:
		stmt.addDiag("malformed goto target")
	}
}

// classifyLabelOrCommand recognizes the two label forms and otherwise
// treats the line as a command: an assignment or an expression. A
// numbered label is a bare number standing alone on the line; a name
// label is one name followed by a colon, the colon dropped.
func classifyLabelOrCommand(stmt *Stmt, tokens []token, text string) {
	if len(tokens) == 1 && tokens[0].kind == tkNumber {
		stmt.Kind = Label
		stmt.Label = text
		return
	}
	if len(tokens) == 2 && text[len(text)-1] == ':' &&
		tokens[0].kind == tkName && tokens[1].text == ":" && validTargetName(tokens[0]) {
		stmt.Kind = Label
		stmt.Label = strings.TrimSpace(text[:len(text)-1])
		return
	}
	classifyCommand(stmt, tokens)
}

// classifyCommand splits a command line into an assignment and an
// expression. An assignment is one target name, optionally indexed, then
// a lone = operator, then at least one value token. Anything else with a
// lone = anywhere is a malformed assignment; the rest must form a valid
// expression.
func classifyCommand(stmt *Stmt, tokens []token) {
	stmt.Kind = Expression
	if checkGroups(stmt, tokens) {
		// The line's defect is a group; the generic assignment and
		// expression checks stand down.
		return
	}
	if target, index, value, ok := leadingAssignment(tokens); ok {
		if !validTargetName(target) {
			stmt.addDiag("invalid assignment target")
			return
		}
		if len(value) == 0 {
			stmt.addDiag("malformed assignment")
			return
		}
		stmt.Kind = Assignment
		stmt.Target = target.text
		stmt.TargetIndex = index
		if !isExpression(value) {
			stmt.addDiag("malformed expression")
		}
		return
	}
	if eq := loneEquals(tokens); eq >= 0 {
		if eq > 0 && (tokens[eq-1].kind == tkName || tokens[eq-1].kind == tkNumber) {
			stmt.addDiag("invalid assignment target")
		} else {
			stmt.addDiag("malformed assignment")
		}
		return
	}
	if !isExpression(tokens) {
		stmt.addDiag("malformed expression")
	}
}

// checkGroups reports unbalanced bracket groups on a command line: a
// group that never closes (Quirk 29) and a closer that closes nothing
// (Quirk 30). It reports true when the line's defect is a group.
func checkGroups(stmt *Stmt, tokens []token) bool {
	depth := 0
	surplus := false
	for _, tok := range tokens {
		if tok.kind != tkPunct {
			continue
		}
		switch tok.text {
		case "(", "[":
			depth++
		case ")", "]":
			if depth == 0 {
				surplus = true
			} else {
				depth--
			}
		}
	}
	if surplus {
		stmt.addDiag("surplus closer")
	}
	if depth > 0 {
		stmt.addDiag("unclosed group")
	}
	return surplus || depth > 0
}

// leadingAssignment matches [name ([ index ])] [=] and returns the target
// token, the bracket index text, and the value tokens (possibly empty).
func leadingAssignment(tokens []token) (target token, index string, value []token, ok bool) {
	if len(tokens) < 2 || tokens[0].kind != tkName {
		return token{}, "", nil, false
	}
	rest := tokens[1:]
	if len(rest) > 0 && rest[0].text == "[" {
		depth := 0
		closeAt := -1
		for i, tok := range rest {
			if tok.text == "[" {
				depth++
			} else if tok.text == "]" {
				depth--
				if depth == 0 {
					closeAt = i
					break
				}
			}
		}
		if closeAt < 2 {
			return token{}, "", nil, false
		}
		index = exprText(rest[1:closeAt])
		rest = rest[closeAt+1:]
	}
	if len(rest) == 0 || rest[0].kind != tkOp || rest[0].text != "=" {
		return token{}, "", nil, false
	}
	return tokens[0], index, rest[1:], true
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
