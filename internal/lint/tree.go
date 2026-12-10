package lint

import "pcm-lang/internal/syntax"

// walkStmts visits every statement of the tree in document order: each
// statement, then its block bodies. Findings appended in walk order sort
// into the same physical-line sequence.
func walkStmts(stmts []*syntax.Stmt, visit func(*syntax.Stmt)) {
	for _, stmt := range stmts {
		visit(stmt)
		walkStmts(stmt.Body, visit)
		walkStmts(stmt.ElseBody, visit)
	}
}

// walkExpr visits every node of one expression once, in the order the
// tokens were written: a node's visit comes before its children's, except
// an attribute's name, which follows its receiver the way the scan read
// the dot invisibly. Each node's children walk left to right — a call's
// callee chain before its arguments, an index's base before its bracket.
// tail tells the visitor the node stands in a call's callee chain, where
// the name at the call's opening parenthesis is the callee and not an
// operand; an attribute resets it for its own receiver.
func walkExpr(e *syntax.Expr, tail bool, visit func(e *syntax.Expr, tail bool)) {
	if e == nil {
		return
	}
	switch e.Kind {
	case syntax.CallExpr:
		walkExpr(e.X, true, visit)
		for _, arg := range e.Args {
			walkExpr(arg, false, visit)
		}
		visit(e, tail)
	case syntax.AttrExpr:
		walkExpr(e.X, false, visit)
		visit(e, tail)
	case syntax.GroupExpr, syntax.UnaryExpr:
		visit(e, tail)
		walkExpr(e.X, false, visit)
	case syntax.IndexExpr:
		visit(e, tail)
		walkExpr(e.X, false, visit)
		walkExpr(e.Y, false, visit)
	case syntax.BinaryExpr:
		visit(e, tail)
		walkExpr(e.X, false, visit)
		walkExpr(e.Y, false, visit)
	default:
		visit(e, tail)
	}
}

// statementLine builds the masked-line view of one parsed statement: the
// parser's comment-cut statement text, one-for-one string mask included.
// ok is false when the line's quoting does not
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
