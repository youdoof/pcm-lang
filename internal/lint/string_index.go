package lint

import (
	"fmt"
	"regexp"
	"strings"

	"pcm-lang/internal/syntax"
)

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

// fractionalIndexMessage states the fractional-index defect (quirk 35) and
// the fix. The manual's index rule — an integer literal or a parameter with
// an integer value — is Documented; the outcome of a fractional index at
// run time is not stated here, and the kind can rise when build evidence
// lands (docs/grammar.md, quirk 35).
const fractionalIndexMessage = "The index is the fractional number %s; use an integer literal or a parameter with an integer value for the index."

var fractionalLiteral = regexp.MustCompile(`^[0-9]+\.[0-9]*$`)

// fractionalIndexFindings reports an indexed access whose bracket content is
// a fractional number literal (quirk 35, a default warning). A clean
// assignment or command line carries its indexed accesses as structure, and
// the check walks the parsed expressions for an index node that is one
// fractional number; every other statement keeps the masked-line scan over
// its bracket groups, the same split the string-literal-index check uses.
// The per-line cap mirrors that check.
func fractionalIndexFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	seen := make(map[int]bool)
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || isJumpLabel(line.text) {
			return
		}
		index := ""
		switch stmt.Kind {
		case syntax.Assignment:
			if stmt.Value != nil && (stmt.TargetIndex == "" || stmt.TargetIndexExpr != nil) {
				index = exprFractionalLiteralIndex(stmt.TargetIndexExpr)
				if index == "" {
					index = exprFractionalLiteralIndex(stmt.Value)
				}
			}
		case syntax.Expression:
			if !stmt.Degraded && stmt.Value != nil {
				index = exprFractionalLiteralIndex(stmt.Value)
			}
		}
		if index == "" {
			index = hasFractionalLiteralIndex(line.maskedCode)
		}
		if index != "" && !seen[line.number] {
			seen[line.number] = true
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Warning,
				Message: fmt.Sprintf(fractionalIndexMessage, index),
			})
		}
	})
	return findings
}

// exprFractionalLiteralIndex returns the text of the first fractional number
// literal used as an index in the expression, or "".
func exprFractionalLiteralIndex(expr *syntax.Expr) string {
	if expr == nil {
		return ""
	}
	if expr.Kind == syntax.IndexExpr && expr.Y != nil && expr.Y.Kind == syntax.NumberExpr &&
		strings.Contains(expr.Y.Text, ".") {
		return expr.Y.Text
	}
	for _, arg := range expr.Args {
		if index := exprFractionalLiteralIndex(arg); index != "" {
			return index
		}
	}
	if index := exprFractionalLiteralIndex(expr.X); index != "" {
		return index
	}
	return exprFractionalLiteralIndex(expr.Y)
}

// hasFractionalLiteralIndex scans masked code for a bracket group whose
// content is one fractional number literal — digits with a decimal point —
// and returns the content as written, or "".
func hasFractionalLiteralIndex(code string) string {
	var starts []int
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '[':
			starts = append(starts, i+1)
		case ']':
			if len(starts) > 0 {
				start := starts[len(starts)-1]
				starts = starts[:len(starts)-1]
				if content := strings.TrimSpace(code[start:i]); fractionalLiteral.MatchString(content) {
					return content
				}
			}
		}
	}
	return ""
}
