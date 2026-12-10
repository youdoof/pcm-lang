package lint

import "pcm-lang/internal/syntax"

// unterminatedStringFindings reports the lines whose quoting does not
// close. The parser's lexer decides this from the line's real string
// tokens — an unterminated literal consumes the rest of the line — so the
// check evaluates over the parsed tree. The parser cuts the comment at the
// first // outside a string literal, so a // inside a string keeps the
// closing quote and the line is not reported.
func unterminatedStringFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	var walk func(stmts []*syntax.Stmt)
	walk = func(stmts []*syntax.Stmt) {
		for _, stmt := range stmts {
			if stmt.Unterminated {
				findings = append(findings, Finding{
					Line:    stmt.Line,
					Kind:    Error,
					Message: "This string literal has no closing quote.",
				})
			}
			walk(stmt.Body)
			walk(stmt.ElseBody)
		}
	}
	walk(tree.Stmts)
	return findings
}
