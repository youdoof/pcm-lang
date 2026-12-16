package lint

import (
	"fmt"
	"testing"
)

func TestJumpBackInsideLoopAnalyze(t *testing.T) {
	const forPass = "the rest of this pass is skipped, and the index steps before the label runs."
	const repeatPass = "the rest of this pass is skipped, and the until condition is still tested before the label runs."
	const escapes = "On the last pass the jump leaves the loop, and no label outside the loop can catch it, so the script starts again with the jump still pending, skips every line, and may never end. To stay in this pass, put the label after the goto, and add a label after the loop to catch the last pass."
	const caught = "To stay in this pass, put the label after the goto."
	nextPass := func(line int, label string, labelLine int, loop string, loopLine int, pass, tail string) Finding {
		return Finding{line, Warning, fmt.Sprintf("This goto lands on the label %s at line %d only on the next pass of the %s at line %d: %s %s", label, labelLine, loop, loopLine, pass, tail), CheckGotoBackInLoopBody}
	}
	leavesRepeat := func(line, repeatLine int) Finding {
		return Finding{line, Warning, fmt.Sprintf("This goto leaves the repeat at line %d: every later pass skips the body, but the until condition is still tested after each pass, so the loop never ends unless that condition is already true. Put the label after the goto inside the repeat body, or end the loop with its until condition.", repeatLine), CheckGotoOutOfRepeat}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a for body's earlier label with no catch outside", "for i = 1 to 3\nback:\nif a then\ngoto back\nendif\nnext i", []Finding{nextPass(4, "back", 2, "for", 1, forPass, escapes)}},
		{"a repeat body's earlier label with no catch outside", "repeat\nback:\nif a then\ngoto back\nendif\nuntil b", []Finding{nextPass(4, "back", 2, "repeat", 1, repeatPass, escapes)}},
		{"an unconditional jump back in a for body", "for i = 1 to 3\nback:\ngoto back\nnext i", []Finding{nextPass(3, "back", 2, "for", 1, forPass, escapes)}},
		{"a top-level label after the loop catches the escape", "for i = 1 to 3\nback:\ngoto back\nnext i\nback:", []Finding{nextPass(3, "back", 2, "for", 1, forPass, caught)}},
		{"a top-level label before the loop catches the escape by restart", "back:\nrepeat\nback:\nif a then\ngoto back\nendif\nuntil b", []Finding{nextPass(5, "back", 3, "repeat", 2, repeatPass, caught)}},
		{"an outer body's later label catches the escape", "repeat\nfor i = 1 to 2\nback:\ngoto back\nnext i\nback:\nuntil b", []Finding{nextPass(4, "back", 3, "for", 2, forPass, caught)}},
		{"an outer body's earlier label catches the escape", "for j = 1 to 2\nback:\nfor i = 1 to 2\nback:\ngoto back\nnext i\nnext j", []Finding{nextPass(5, "back", 4, "for", 3, forPass, caught)}},
		{"a for inside a repeat names the for", "repeat\nfor i = 1 to 2\nback:\ngoto back\nnext i\nuntil b", []Finding{nextPass(4, "back", 3, "for", 2, forPass, escapes)}},
		{"an inner for's jump to the outer body's label names the outer loop", "for j = 1 to 2\nback:\nfor i = 1 to 2\ngoto back\nnext i\nnext j", []Finding{nextPass(4, "back", 2, "for", 1, forPass, escapes)}},
		{"a jump from a case branch inside the body", "for i = 1 to 2\nback:\nselectCase a\ncase 1\ngoto back\nendSelect\nnext i", []Finding{nextPass(5, "back", 2, "for", 1, forPass, escapes)}},
		{"each jump back is reported", "for i = 1 to 2\nback:\nif a then\ngoto back\nendif\nif b then\ngoto back\nendif\nnext i", []Finding{nextPass(4, "back", 2, "for", 1, forPass, escapes), nextPass(7, "back", 2, "for", 1, forPass, escapes)}},

		{"a label later in the same body", "for i = 1 to 2\ngoto in\nx = 1\nin:\nnext i", nil},
		{"a later label in the body outranks an earlier one", "for i = 1 to 2\nin:\ngoto in\nin:\nnext i", nil},
		{"a later label in the outer body, no earlier one in the inner", "for j = 1 to 2\nfor i = 1 to 2\ngoto in\nnext i\nin:\nnext j", nil},
		{"a jump back to a top-level label only", "back:\nfor i = 1 to 2\nif a then\ngoto back\nendif\nnext i", nil},
		{"a repeat inside a for keeps quirk 73 alone", "for i = 1 to 2\nback:\nrepeat\ngoto back\nuntil b\nnext i", []Finding{leavesRepeat(4, 3)}},
		{"a jump back that never runs", "for i = 1 to 2\nback:\ngoto on\ngoto back\non:\nnext i", nil},
		{"a degraded goto keeps quirk 21 alone", "for i = 1 to 2\nback:\ngoto back b\nnext i", []Finding{
			{3, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto},
		}},
		{"a for closed by another kind's closer yields to the block findings", "for i = 1 to 2\nback:\ngoto back\nendif", []Finding{
			{1, Error, "Missing next for this for block.", CheckUnclosedBlock},
			{4, Error, "This endif closes the for block opened at line 1. Close each block with its own closing keyword.", CheckStrayCloser},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, Options{})
			checkFindings(t, got, tt.want)
		})
	}
}
