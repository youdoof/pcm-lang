package lint

import "pcm-lang/internal/syntax"

const (
	unterminatedStringMessage = "This string literal has no closing quote."
	commentInStringMessage    = "The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals."
)

// unterminatedStringFindings reports the lines whose quoting does not
// close. The parser's lexer decides this from the line's real string
// tokens — an unterminated literal consumes the rest of the line — so the
// check evaluates over the parsed tree. The parser cuts the comment at the
// first // on the line, quoted text included, so a // inside a string the
// author closed cuts the closing quote away; that line gets its own
// message naming the // as the cause.
func unterminatedStringFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	var walk func(stmts []*syntax.Stmt)
	walk = func(stmts []*syntax.Stmt) {
		for _, stmt := range stmts {
			if stmt.Unterminated {
				message := unterminatedStringMessage
				if stmt.CommentInString {
					message = commentInStringMessage
				}
				findings = append(findings, Finding{Line: stmt.Line, Kind: Error, Message: message, Check: CheckUnterminatedString})
			}
			walk(stmt.Body)
			walk(stmt.ElseBody)
		}
	}
	walk(tree.Stmts)
	return findings
}
