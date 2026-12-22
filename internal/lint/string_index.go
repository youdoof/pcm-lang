package lint

import (
	"fmt"
	"regexp"
	"slices"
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
// parsed condition slot (an if or until condition, a selectCase test) is
// read from its tree alone, and so is a sound for header's set of field
// trees, and a case line's match-part trees when every part parses; a
// shifted for header is quirk 5's alone, and a goto line is never read (its
// destination is label text). A statement whose expression the parser
// could not fully parse, a for header the verdict faulted, and a case line
// with a part that does not parse keep the masked line scan; the scan is
// what reproduces today's findings there. Each statement is its own
// physical line, so a line reports at most once, as the line scan did.
func stringIndexFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stringIndexFired(stmt) {
			findings = append(findings, Finding{
				Line:    stmt.Line,
				Kind:    Error,
				Message: "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes.",
				Check:   CheckStringIndex,
			})
		}
	})
	return findings
}

// stringIndexFired reports whether quirk 34 speaks for the statement.
func stringIndexFired(stmt *syntax.Stmt) bool {
	line, ok := statementLine(stmt)
	if !ok || stmt.Kind == syntax.Label || isGotoLine(stmt) || hasDroppedTail(stmt) || forHeaderShifted(stmt) {
		// A dropped tail is quirk 49's alone, and a shifted for header
		// quirk 5's.
		return false
	}
	if stmt.CondExpr != nil {
		// A parsed condition slot is the whole slot; the scan has nothing
		// more to see in it.
		return exprHasStringLiteralIndex(stmt.CondExpr)
	}
	if units := forHeaderUnits(stmt); stmt.Kind == syntax.For && units != nil {
		// A sound for header's fields are the whole header past its index.
		return slices.ContainsFunc(units, exprHasStringLiteralIndex)
	}
	if units := casePartUnits(stmt); stmt.Kind == syntax.Case && units != nil {
		// So are a case line's match parts, when every part parses.
		return slices.ContainsFunc(units, exprHasStringLiteralIndex)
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
	return fired || hasStringLiteralIndex(line.maskedCode)
}

// exprHasStringLiteralIndex reports whether the expression contains an
// indexed access whose index is one string literal, however deeply the
// access nests.
func exprHasStringLiteralIndex(expr *syntax.Expr) bool {
	found := false
	walkExpr(expr, false, func(e *syntax.Expr, _ bool) {
		if e.Kind == syntax.IndexExpr && e.Y != nil && e.Y.Kind == syntax.StringExpr {
			found = true
		}
	})
	return found
}

// fractionalIndexMessage states the fractional-index defect (quirk 35) and
// the fix. The manual's index rule — an integer literal or a parameter with
// an integer value — is Documented; the outcome of a fractional index at
// run time is not stated here, and the kind can rise when build evidence
// lands (docs/grammar.md, quirk 35).
const fractionalIndexMessage = "The index is the fractional number %s; use an integer literal or a parameter with an integer value for the index."

var fractionalLiteral = regexp.MustCompile(`^[0-9]+\.[0-9]*$`)

// fractionalIndexFindings reports an indexed access whose bracket content is
// a fractional number literal (quirk 35, a default warning). An assignment,
// a clean command line, and a parsed condition slot carry their indexed
// accesses as structure, and the check walks the parsed expressions for an
// index that is one fractional number, an assignment's target pairs first.
// A slot that does not parse, and every other statement, keeps the
// masked-line scan over its bracket groups. The per-line cap mirrors the
// string-literal-index check's.
func fractionalIndexFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	seen := make(map[int]bool)
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || stmt.Kind == syntax.Label || isGotoLine(stmt) || forHeaderShifted(stmt) {
			return
		}
		index := ""
		switch {
		case stmt.CondExpr != nil:
			// A parsed condition slot is read from its tree alone.
			if index = exprFractionalLiteralIndex(stmt.CondExpr); index == "" {
				return
			}
		case stmt.Kind == syntax.For && stmt.ForFault == syntax.ForSound:
			// So is a sound for header's set of field trees.
			for _, unit := range forHeaderUnits(stmt) {
				if index == "" {
					index = exprFractionalLiteralIndex(unit)
				}
			}
			if index == "" {
				return
			}
		case stmt.Kind == syntax.Case && casePartUnits(stmt) != nil:
			// And so is a case line whose match parts all parse.
			for _, unit := range casePartUnits(stmt) {
				if index == "" {
					index = exprFractionalLiteralIndex(unit)
				}
			}
			if index == "" {
				return
			}
		case stmt.Kind == syntax.Assignment:
			// The target is read from its trees whatever the value holds.
			if index = targetFractionalLiteralIndex(stmt); index == "" {
				index = exprFractionalLiteralIndex(stmt.Value)
			}
		case stmt.Kind == syntax.Expression:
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
				Check:   CheckFractionalIndex,
			})
		}
	})
	return findings
}

// targetFractionalLiteralIndex returns the text of the first fractional
// number literal used as an index in an assignment's target, or "". A target
// index tree is the bracket pair's content, not an index node, so the content
// itself can be the number. A pair that does not parse has no tree.
func targetFractionalLiteralIndex(stmt *syntax.Stmt) string {
	for _, content := range append([]*syntax.Expr{stmt.TargetIndexExpr}, stmt.TargetMoreIndexExprs...) {
		if isFractionalLiteral(content) {
			return content.Text
		}
		if index := exprFractionalLiteralIndex(content); index != "" {
			return index
		}
	}
	return ""
}

// isFractionalLiteral reports whether the expression is one unsigned number
// literal with a decimal point, as in 4.9 or .5.
func isFractionalLiteral(expr *syntax.Expr) bool {
	return expr != nil && expr.Kind == syntax.NumberExpr && strings.Contains(expr.Text, ".")
}

// exprFractionalLiteralIndex returns the text of the first fractional number
// literal used as an index in the expression, or "". First is the walk's
// written order: within one call the callee chain is walked before its
// arguments, and an index node is visited before its own operands.
func exprFractionalLiteralIndex(expr *syntax.Expr) string {
	found := ""
	walkExpr(expr, false, func(e *syntax.Expr, _ bool) {
		if found == "" && e.Kind == syntax.IndexExpr && isFractionalLiteral(e.Y) {
			found = e.Y.Text
		}
	})
	return found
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
