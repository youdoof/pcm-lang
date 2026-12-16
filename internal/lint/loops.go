package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

const stepZeroMessage = "step 0 adds nothing to the index. Use a nonzero step."

// loopFindings warns about the for loops whose header or body works
// against the documented loop semantics. Both warnings are shape checks:
// they recognize literal tokens and assignment targets without evaluating
// values.
//
// The checks evaluate over the shared flow pass's real loop extents and
// the parser's for-headers: the flow pass binds each for opener line to
// its parsed statement, the step-0 predicate reads that statement's
// rebuilt header line, and the reassignment check walks the loop's own
// subtree — the tree's extent, which is why an unclosed loop still
// participates and a stray closer of another kind ends the extent where
// the tree says it ends.
func loopFindings(tree *syntax.Tree, f *flow) []Finding {
	var findings []Finding
	seen := make(map[reassignmentKey]bool)
	for _, fb := range f.blocks {
		if fb.stmt.Kind != syntax.For {
			continue
		}
		header, ok := statementLine(fb.stmt)
		if !ok {
			continue
		}
		// A shifted header is quirk 5's alone; its step is not the one
		// written.
		if !forHeaderShifted(fb.stmt) && stepIsZero(fb.stmt, header.maskedCode) {
			findings = append(findings, Finding{fb.open, Warning, stepZeroMessage, CheckZeroStep})
		}
		index := loopIndex(fb.stmt, header)
		if !forIndexName.MatchString(index) {
			continue
		}
		findings = append(findings, reassignmentFindings(fb.stmt, index, seen)...)
	}
	return findings
}

// reassignmentKey deduplicates the reassignment warnings per loop index and
// statement: nested loops sharing one index both count the same body
// statement and report it once, while loops with different indexes judge
// the same statement against their own index.
type reassignmentKey struct {
	index string
	stmt  *syntax.Stmt
}

// loopIndex returns the loop index name the reassignment check matches
// against. A header the parser parsed cleanly carries its index as
// structure; a degraded header keeps the shipped masked-line cut, which is
// what reproduces today's answer on the header-split shapes (`for total`,
// whose mid-name `to` derails the parser's split, and trailing junk after
// the step value, which fails the parser's part check while the shipped
// field predicates still read the header). The two extractions agree on
// every header the shipped pairing let through, and the missing-closer
// diagnostic an unclosed loop carries also routes through the fallback,
// where it extracts the same name.
func loopIndex(stmt *syntax.Stmt, header sourceLine) string {
	if !stmt.Degraded && forIndexName.MatchString(stmt.Index) {
		return stmt.Index
	}
	return forHeaderIndex(header.maskedCode)
}

// reassignmentFindings walks the loop's own subtree — the statements the
// parser nested inside the for — and reports plain assignments to the loop
// index. The tree is the extent: an unclosed loop still has a subtree, and
// the walk ends where the tree says the loop's statements end. Each
// statement is judged once across the whole run — the seen map is shared —
// so a body line nested loops with one index both count reports once.
func reassignmentFindings(loop *syntax.Stmt, index string, seen map[reassignmentKey]bool) []Finding {
	var findings []Finding
	walkStmts(loop.Body, func(stmt *syntax.Stmt) {
		key := reassignmentKey{index, stmt}
		if seen[key] {
			return
		}
		seen[key] = true
		line, ok := statementLine(stmt)
		if !ok {
			return
		}
		if assignsIndex(line, index) {
			message := fmt.Sprintf("The loop index %s is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", index)
			findings = append(findings, Finding{stmt.Line, Warning, message, CheckLoopIndexReassigned})
		}
	})
	return findings
}

// stepIsZero reports whether a for header carries the literal step value 0:
// a sound header's step tree is the number 0, and a header the verdict
// faulted keeps the masked line scan.
func stepIsZero(stmt *syntax.Stmt, header string) bool {
	if stmt.ForFault == syntax.ForSound {
		return stmt.StepExpr != nil && stmt.StepExpr.Kind == syntax.NumberExpr && stmt.StepExpr.Text == "0"
	}
	fields := strings.Fields(header)
	for i := 0; i+1 < len(fields); i++ {
		if strings.EqualFold(fields[i], "step") && fields[i+1] == "0" {
			return true
		}
	}
	return false
}

// assignsIndex reports whether the line is a plain assignment whose target is
// exactly the given index name. Indexed writes keep a separate name space and
// stay excluded. The index name is expected to already pass forIndexName at
// the caller; a digit-leading single token line is a jump label, not an
// assignment, and is rejected here as well.
func assignsIndex(line sourceLine, index string) bool {
	if !line.wellQuoted || isJumpLabel(line.text) {
		return false
	}
	target, assigned := assignmentTarget(line.maskedCode)
	return assigned && target == index
}
