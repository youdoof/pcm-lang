package syntax

import "strings"

// FirstChangedStatement compares two spellings of one script and returns the
// line of the first statement that is not the same in both, or 0. Statements
// are the same when they sit on the same line, have the same kind, and hold
// the same tokens in every slot: the target, the value, a condition, or one
// field of a for header. The tokens are compared slot by slot because whole
// lines would not do: x=-12 holds =- as one token until the assignment is
// split off, and 1then is one name until the header is cut.
//
// Text that is no token sequence is compared as written: a case line, whose
// spacing CALYPSO reads, a jump label or destination, and a line with an
// unclosed quote.
func FirstChangedStatement(before, after string) int {
	oldTree, _ := Parse(before)
	newTree, _ := Parse(after)
	olds, news := inOrder(oldTree.Stmts, nil), inOrder(newTree.Stmts, nil)
	for i, stmt := range olds {
		if i >= len(news) || stmt.Line != news[i].Line || !sameStatement(stmt, news[i]) {
			return stmt.Line
		}
	}
	if len(news) > len(olds) {
		return news[len(olds)].Line
	}
	return 0
}

// inOrder appends the statements and everything nested in them to list, in
// source order.
func inOrder(stmts, list []*Stmt) []*Stmt {
	for _, stmt := range stmts {
		list = append(list, stmt)
		list = inOrder(stmt.Body, list)
		list = inOrder(stmt.ElseBody, list)
	}
	return list
}

func sameStatement(a, b *Stmt) bool {
	if a.Kind != b.Kind || a.Unterminated != b.Unterminated {
		return false
	}
	if a.Unterminated || a.Kind == Case || a.Kind == Goto || a.Kind == Label {
		return a.Text == b.Text
	}
	slotsA, slotsB := slots(a), slots(b)
	if len(slotsA) != len(slotsB) {
		return false
	}
	for i := range slotsA {
		if !sameTokens(slotsA[i], slotsB[i]) {
			return false
		}
	}
	return true
}

// slots returns the tokens of each part the statement is cut into.
func slots(stmt *Stmt) [][]token {
	switch stmt.Kind {
	case If:
		_, rest, _ := leadingWord(stmt.Text)
		condition, after, found := strings.Cut(rest, "then")
		if !found {
			return lexSlots(condition)
		}
		return lexSlots(condition, after)
	case For:
		if stmt.HasStep {
			return lexSlots(stmt.Index, stmt.Start, stmt.End, stmt.Step)
		}
		return lexSlots(stmt.Index, stmt.Start, stmt.End)
	}
	tokens, _ := lexLine(stmt.Text)
	return [][]token{splitGluedSign(tokens)}
}

func lexSlots(texts ...string) [][]token {
	lists := make([][]token, len(texts))
	for i, text := range texts {
		lists[i], _ = lexLine(text)
	}
	return lists
}

func sameTokens(a, b []token) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].kind != b[i].kind || a[i].text != b[i].text || a[i].exponent != b[i].exponent {
			return false
		}
	}
	return true
}
