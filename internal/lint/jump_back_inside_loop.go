package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

const jumpBackInsideLoopMessage = "This goto lands on the label %s at line %d only on the next pass of the %s at line %d: %s %s"

const (
	jumpBackForPass    = "the rest of this pass is skipped, and the index steps before the label runs."
	jumpBackRepeatPass = "the rest of this pass is skipped, and the until condition is still tested before the label runs."
	jumpBackEscapes    = "On the last pass the jump leaves the loop, and no label outside the loop can catch it, so the script starts again with the jump still pending, skips every line, and may never end. To stay in this pass, put the label after the goto, and add a label after the loop to catch the last pass."
	jumpBackCaught     = "To stay in this pass, put the label after the goto."
)

// jumpBackInsideLoopFinding reports quirk 87: a goto that some path runs
// inside a for or repeat body and that lands on an earlier label of an
// enclosing loop body on that loop's next pass. The flow pass lists such
// labels innermost first, and only when no label later in the same pass
// catches the jump; a target listed after the first one sits outside that
// loop's body and catches the jump once no pass is left. The loop holding the
// first such label is named. A goto quirk 73 reports is left to it, and one
// inside a block that never closes or closes with another kind's closer
// yields to the block findings.
func jumpBackInsideLoopFinding(f *flow, g flowGoto, paths map[*syntax.Stmt][]defStep) (Finding, bool) {
	if f.skipped[g.stmt.Line] {
		return Finding{}, false
	}
	for _, step := range paths[g.stmt] {
		if blk, ok := f.byOpen[step.block.Line]; ok && !blk.paired {
			return Finding{}, false
		}
	}
	for i, line := range g.targets {
		label := f.labelAt[line]
		labelPath := paths[label]
		if len(labelPath) == 0 || label.Line > g.stmt.Line {
			continue
		}
		loop := labelPath[len(labelPath)-1].block
		kind, pass := "for", jumpBackForPass
		if loop.Kind == syntax.Repeat {
			kind, pass = "repeat", jumpBackRepeatPass
		}
		tail := jumpBackEscapes
		if i < len(g.targets)-1 {
			tail = jumpBackCaught
		}
		return Finding{g.stmt.Line, Warning, fmt.Sprintf(jumpBackInsideLoopMessage, label.Label, label.Line, kind, loop.Line, pass, tail), CheckGotoBackInLoopBody}, true
	}
	return Finding{}, false
}
