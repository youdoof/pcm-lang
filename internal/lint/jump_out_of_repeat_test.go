package lint

import (
	"fmt"
	"testing"
)

func TestJumpOutOfRepeatAnalyze(t *testing.T) {
	leaves := func(line, repeatLine int) Finding {
		return Finding{line, Warning, fmt.Sprintf("This goto leaves the repeat at line %d: every later pass skips the body, but the until condition is still tested after each pass, so the loop never ends unless that condition is already true. Put the label after the goto inside the repeat body, or end the loop with its until condition.", repeatLine), CheckGotoOutOfRepeat}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a jump to a label after the loop", "repeat\nn = n + 1\ngoto out\nuntil n > 3\nout:", []Finding{leaves(3, 1)}},
		{"a jump from a branch inside the body", "repeat\nif a then\ngoto out\nendif\nuntil b\nout:", []Finding{leaves(3, 1)}},
		{"a jump back to a top-level label before the loop", "top:\nrepeat\ngoto top\nuntil b", []Finding{leaves(3, 2)}},
		{"the innermost repeat left is named", "repeat\nrepeat\ngoto out\nuntil a\nuntil b\nout:", []Finding{leaves(3, 2)}},
		{"leaving an inner repeat for a label in the outer body", "repeat\nrepeat\ngoto mid\nuntil a\nmid:\nuntil b", []Finding{leaves(3, 2)}},
		{"a jump out of a for inside a repeat", "repeat\nfor i = 1 to 2\ngoto out\nnext i\nuntil b\nout:", []Finding{leaves(3, 1)}},
		{"a jump out from a case branch inside the body", "repeat\nselectCase a\ncase 1\ngoto out\nendSelect\nuntil b\nout:", []Finding{leaves(4, 1)}},
		{"a case branch's later label keeps the jump inside", "repeat\nselectCase a\ncase 1\ngoto in\nin:\nendSelect\nuntil b", nil},
		{"each jump out is reported", "repeat\nif a then\ngoto out\nendif\nif b then\ngoto out\nendif\nuntil c\nout:", []Finding{leaves(3, 1), leaves(6, 1)}},

		{"a label later in the same body", "repeat\ngoto in\nx = 1\nin:\nuntil b", nil},
		{"a label later in a block inside the body", "repeat\nif a then\ngoto in\nx = 1\nin:\nendif\nuntil b", nil},
		{"a jump from a branch to a later label in the body", "repeat\nif a then\ngoto in\nendif\nx = 1\nin:\nuntil b\nin:", nil},
		{"a label earlier in the same body waits for the next pass (quirk 87 alone)", "repeat\nin:\nif a then\ngoto in\nendif\nuntil b\nin:", []Finding{
			{4, Warning, "This goto lands on the label in at line 2 only on the next pass of the repeat at line 1: the rest of this pass is skipped, and the until condition is still tested before the label runs. To stay in this pass, put the label after the goto.", CheckGotoBackInLoopBody},
		}},
		{"a jump out of a for body", "for i = 1 to 3\ngoto out\nnext i\nout:", nil},
		{"a jump out that never runs", "repeat\ngoto in\ngoto out\nin:\nuntil b\nout:", nil},
		{"a degraded goto keeps quirk 21 alone", "repeat\ngoto a b\nuntil c", []Finding{
			{2, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto},
		}},
		{"a dangling goto keeps quirk 69 alone", "repeat\ngoto out\nuntil b", []Finding{
			{2, Error, "This goto names out, but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel},
		}},
		{"a repeat closed by another kind's closer yields to the block findings", "repeat\ngoto out\nendif\nout:", []Finding{
			{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock},
			{3, Error, "This endif closes the repeat block opened at line 1. Close each block with its own closing keyword.", CheckStrayCloser},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, Options{})
			checkFindings(t, got, tt.want)
		})
	}
}
