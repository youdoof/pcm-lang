package lint

import "pcm-lang/internal/syntax"

// stringIndexFindings reports indexed accesses whose bracket content is a
// single string literal, one finding per line. Only the literal form is
// flagged; index expressions in general are out of scope.
//
// A clean assignment and a fully parsed command line carry their indexed
// accesses as structure, so the check walks the parsed target index and
// value expression for an index node whose index is a string literal —
// that walk sees exactly the bracket pairs the masked line scan sees,
// because a fully parsed expression consumes every token of its line. A
// statement whose expression the parser could not fully parse, and every
// statement kind whose slots are still text (the condition and header
// text, case match lists, goto destinations), keeps the masked line scan;
// the scan is what reproduces today's findings there until the
// condition-slot wiring lands. The per-line cap mirrors the line scan,
// which reports at most once per line even where the tree represents one
// physical line twice (an inline repeat's body).
func stringIndexFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	seen := make(map[int]bool)
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || isJumpLabel(line.text) {
			return
		}
		fired := false
		switch stmt.Kind {
		case syntax.Assignment:
			// Both expression slots parse, or the line keeps the scan: a
			// failed index or value parse leaves bracket pairs the tree no
			// longer names, and the scan sees them as written.
			if stmt.Value != nil && (stmt.TargetIndex == "" || stmt.TargetIndexExpr != nil) {
				fired = exprHasStringLiteralIndex(stmt.TargetIndexExpr) ||
					exprHasStringLiteralIndex(stmt.Value)
			}
		case syntax.Expression:
			if stmt.Value != nil {
				fired = exprHasStringLiteralIndex(stmt.Value)
			}
		}
		if !fired {
			fired = hasStringLiteralIndex(line.maskedCode)
		}
		if fired && !seen[line.number] {
			seen[line.number] = true
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Error,
				Message: "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes.",
			})
		}
	})
	return findings
}

// exprHasStringLiteralIndex reports whether the expression contains an
// indexed access whose index is one string literal, however deeply the
// access nests.
func exprHasStringLiteralIndex(expr *syntax.Expr) bool {
	if expr == nil {
		return false
	}
	if expr.Kind == syntax.IndexExpr && expr.Y != nil && expr.Y.Kind == syntax.StringExpr {
		return true
	}
	for _, arg := range expr.Args {
		if exprHasStringLiteralIndex(arg) {
			return true
		}
	}
	return exprHasStringLiteralIndex(expr.X) || exprHasStringLiteralIndex(expr.Y)
}
