package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

const jumpOutOfRepeatMessage = "This goto leaves the repeat at line %d: every later pass skips the body, but the until condition is still tested after each pass, so the loop never ends unless that condition is already true. Put the label after the goto inside the repeat body, or end the loop with its until condition."

// jumpOutOfRepeatFinding reports quirk 73: a goto that some path runs,
// inside a repeat body, none of whose landing labels sits inside the
// innermost repeat holding it. The until test runs after every pass even
// while the destination is pending, so the later passes skip the body and
// the loop ends only if its condition is already true. A label earlier in
// the body that a later pass may land on keeps the jump inside the loop. A
// goto with no landing label keeps quirks 69 and 70, and one inside a block
// that never closes or closes with another kind's closer yields to the block
// findings.
func jumpOutOfRepeatFinding(f *flow, g flowGoto, paths map[*syntax.Stmt][]defStep) (Finding, bool) {
	if f.skipped[g.stmt.Line] {
		return Finding{}, false
	}
	path := paths[g.stmt]
	var loop *syntax.Stmt
	for _, step := range path {
		if blk, ok := f.byOpen[step.block.Line]; ok && !blk.paired {
			return Finding{}, false
		}
		if step.block.Kind == syntax.Repeat {
			loop = step.block
		}
	}
	if loop == nil {
		return Finding{}, false
	}
	for _, line := range g.targets {
		for _, step := range paths[f.labelAt[line]] {
			if step.block == loop {
				return Finding{}, false
			}
		}
	}
	return Finding{g.stmt.Line, Warning, fmt.Sprintf(jumpOutOfRepeatMessage, loop.Line), CheckGotoOutOfRepeat}, true
}
