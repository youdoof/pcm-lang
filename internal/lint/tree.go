package lint

import "pcm-lang/internal/syntax"

// walkStmts visits every statement of the tree in document order: each
// statement, then its block bodies. The order matches the physical line
// order the preprocessed line scan produced, so findings appended in walk
// order sort into the same sequence.
func walkStmts(stmts []*syntax.Stmt, visit func(*syntax.Stmt)) {
	for _, stmt := range stmts {
		visit(stmt)
		walkStmts(stmt.Body, visit)
		walkStmts(stmt.ElseBody, visit)
	}
}

// statementLine rebuilds the masked-line view of one parsed statement: the
// same comment-cut text, one-for-one string mask, and quoting state the
// preprocessed line carried. ok is false when the line's quoting does not
// close — the state every masked-line check treats as unreliable.
//
// The statement slots the parser does not carry as structure yet (the if
// and until condition text, the for header, case match lists, goto
// destinations) keep this view; see the ported checks' comments and the
// flip enumeration.
func statementLine(stmt *syntax.Stmt) (line sourceLine, ok bool) {
	masked, wellQuoted := maskStrings(stmt.Text)
	return sourceLine{stmt.Line, stmt.Text, masked, wellQuoted}, wellQuoted
}
