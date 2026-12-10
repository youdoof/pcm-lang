package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

const stepZeroMessage = "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."

// loopFindings warns about the for loops whose header or body works
// against the documented loop semantics. Both warnings are shape checks:
// they recognize literal tokens and assignment targets without evaluating
// values.
//
// The checks evaluate over the shared flow pass's real loop extents and
// the parser's for-headers: the flow pass binds each for opener line to
// its parsed statement, the step-0 predicate reads that statement's
// rebuilt header line, and the reassignment check walks the tree's
// statements in document order between the opener and the closer. Which
// loops participate, and where a loop's body ends, stay the shipped block
// pairing's decisions — read from the tree-sourced block walk the other
// checks share, whose open-block semantics still diverge from the tree's
// own pairing on stray and crossed closers (a stray endif consumes the for
// in the tree while the walk ignores it; a crossed closer discards the for
// in the walk while the tree leaves it open), and that move is the
// deliberate flip's content.
func loopFindings(tree *syntax.Tree, f *flow, blocks []block) []Finding {
	// The shipped pairing's for blocks, by opener line, with the closing
	// line the pairing recorded (0 when the loop never closes). The pairing
	// comes from the tree-sourced block walk the terminator and
	// malformed-closer checks share.
	reliable := make(map[int]int, len(blocks))
	for _, blk := range blocks {
		if blk.kind == forBlock {
			reliable[blk.opening.number] = blk.closing.number
		}
	}
	var findings []Finding
	for _, fb := range f.blocks {
		if fb.stmt.Kind != syntax.For {
			continue
		}
		closing, ok := reliable[fb.open]
		if !ok {
			continue
		}
		header, ok := statementLine(fb.stmt)
		if !ok {
			continue
		}
		if stepIsZero(header.maskedCode) {
			findings = append(findings, Finding{fb.open, Warning, stepZeroMessage})
		}
		index := loopIndex(fb.stmt, header)
		if closing == 0 || !forIndexName.MatchString(index) {
			continue
		}
		findings = append(findings, reassignmentFindings(tree, fb.open, closing, index)...)
	}
	return findings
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

// reassignmentFindings walks the tree's statements in document order and
// reports plain assignments to the loop index strictly between the loop's
// opener and its closer. The walk is bounded by the shipped extent, which
// outlives the tree's pairing on the stray-closer shapes: statements the
// tree filed outside the loop's subtree still fall inside the shipped
// extent's line range, and the filter sees them wherever the tree put
// them. A physical line is judged once, on the first statement seen for
// it — the whole-line view the preprocessed scan evaluated — so an inline
// repeat's body fragment cannot add a verdict the scan never made.
func reassignmentFindings(tree *syntax.Tree, open, close int, index string) []Finding {
	var findings []Finding
	seen := make(map[int]bool)
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stmt.Line <= open || stmt.Line >= close {
			return
		}
		if seen[stmt.Line] {
			return
		}
		seen[stmt.Line] = true
		line, ok := statementLine(stmt)
		if !ok {
			return
		}
		if assignsIndex(line, index) {
			message := fmt.Sprintf("The loop index %s is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body.", index)
			findings = append(findings, Finding{stmt.Line, Warning, message})
		}
	})
	return findings
}

// stepIsZero reports whether a for header carries the literal step value 0.
func stepIsZero(header string) bool {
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
