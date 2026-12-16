package lint

import (
	"fmt"
	"testing"
)

func TestLabelReachabilityAnalyze(t *testing.T) {
	noLabel := func(line int, destination string) Finding {
		return Finding{line, Error, fmt.Sprintf("This goto names %s, but no label in the script has that text. Add the label at the top level, or correct the destination.", destination), CheckUnknownLabel}
	}
	caseOnly := func(line int, destination string, labelLine int, label string) Finding {
		return Finding{line, Error, fmt.Sprintf("This goto names %s, but the label at line %d is %s, and a jump matches label text exactly, case included. Write goto %s, or rename the label.", destination, labelLine, label, label), CheckUnknownLabel}
	}
	inBlock := func(line int, label string, labelLine int, block string) Finding {
		return Finding{line, Warning, fmt.Sprintf("The label %s at line %d is inside %s, so this goto cannot reach it: a jump finds a label after it in its own block or an enclosing one, or at the top level. Move the label to the top level, or put the jump before it in the same block.", label, labelLine, block), CheckGotoIntoBlock}
	}
	misread := func(line int, label string, landing, nearer int) Finding {
		return Finding{line, Warning, fmt.Sprintf("This goto lands on the label %s at line %d, not the nearer one at line %d: a jump back finds the first label with that text. Give the two labels different names.", label, landing, nearer), CheckGotoRepeatedLabel}
	}
	noWayOut := func(line int, label string, labelLine int) Finding {
		return Finding{line, Warning, fmt.Sprintf("This goto jumps back to the label %s at line %d with no other goto between them, so nothing can leave the lines between them. Add a conditional goto between them that leaves the loop, or remove the jump.", label, labelLine), CheckGotoBackWithoutExit}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a forward jump to a named label", "goto done\nx = 1\ndone:", nil},
		{"a forward jump to a numbered label", "goto 20\nx = 1\n20", nil},
		{"a jump to no label", "goto done\nx = 1", []Finding{noLabel(1, "done")}},
		{"leading zeros are part of the text", "goto 020\n20", []Finding{noLabel(1, "020")}},
		{"a label differing only in case is named", "goto Done\nx = 1\ndone:", []Finding{caseOnly(1, "Done", 3, "done")}},
		{"the first case variant is named", "goto DONE\nDone:\ndone:", []Finding{caseOnly(1, "DONE", 2, "Done")}},
		{"an exact label after a case variant is a match", "goto done\nDone:\ndone:", nil},
		{"each dangling goto is reported", "goto a\ngoto b", []Finding{noLabel(1, "a"), noLabel(2, "b")}},
		{"a goto inside a block with no label", "if ready then\ngoto done\nendif", []Finding{noLabel(2, "done")}},
		{"a goto that never runs is still reported", "goto done\ngoto nowhere\ndone:", []Finding{noLabel(2, "nowhere")}},
		{"a degraded goto keeps quirk 21 alone", "goto a b", []Finding{
			{1, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto},
		}},

		// Quirk 70: the only matching labels sit where the goto cannot reach.
		{"a top-level goto to a label inside an if", "goto in\nif a then\nin:\nendif", []Finding{inBlock(1, "in", 3, "the if at line 2")}},
		{"the outermost block the goto is not inside is named", "goto in\nfor i = 1 to 2\nif a then\nin:\nendif\nnext i", []Finding{inBlock(1, "in", 4, "the for at line 2")}},
		{"a label inside an else branch", "goto in\nif a then\nx = 1\nelse\nin:\nendif", []Finding{inBlock(1, "in", 5, "the else branch of the if at line 2")}},
		{"a label in another branch of the goto's if", "if a then\ngoto in\nelse\nin:\nendif", []Finding{inBlock(2, "in", 4, "the else branch of the if at line 1")}},
		{"a label inside a case branch", "goto in\nselectCase a\ncase 1\nin:\nendSelect", []Finding{inBlock(1, "in", 4, "the selectCase at line 2")}},
		{"a label in another case branch", "selectCase a\ncase 1\ngoto in\ncase 2\nin:\nendSelect", []Finding{inBlock(3, "in", 5, "the case at line 4")}},
		{"a label before the goto in an if body", "if a then\nin:\ngoto in\nendif", []Finding{inBlock(3, "in", 2, "the if at line 1")}},
		{"a label in a sibling block before the goto", "if a then\nin:\nendif\ngoto in", []Finding{inBlock(4, "in", 2, "the if at line 1")}},
		{"the first matching label is named", "goto in\nif a then\nin:\nendif\nif b then\nin:\nendif", []Finding{inBlock(1, "in", 3, "the if at line 2")}},
		{"a forward jump within one branch", "if a then\ngoto in\nx = 1\nin:\nendif", nil},
		{"a jump out to an enclosing list", "if a then\ngoto out\nendif\nout:", nil},
		{"a jump back within a loop body (quirk 87 alone)", "for i = 1 to 3\nin:\ngoto in\nnext i", []Finding{
			{3, Warning, "This goto lands on the label in at line 2 only on the next pass of the for at line 1: the rest of this pass is skipped, and the index steps before the label runs. On the last pass the jump leaves the loop, and no label outside the loop can catch it, so the script starts again with the jump still pending, skips every line, and may never end. To stay in this pass, put the label after the goto, and add a label after the loop to catch the last pass.", CheckGotoBackInLoopBody},
		}},
		{"a jump back within a repeat body (quirk 87 alone)", "repeat\nin:\nif a then\ngoto in\nendif\nuntil b", []Finding{
			{4, Warning, "This goto lands on the label in at line 2 only on the next pass of the repeat at line 1: the rest of this pass is skipped, and the until condition is still tested before the label runs. On the last pass the jump leaves the loop, and no label outside the loop can catch it, so the script starts again with the jump still pending, skips every line, and may never end. To stay in this pass, put the label after the goto, and add a label after the loop to catch the last pass.", CheckGotoBackInLoopBody},
		}},
		{"a backward jump to a top-level label", "top:\nif a then\ngoto top\nendif", nil},
		{"a label in a block that never closes yields", "goto in\nif a then\nin:", []Finding{
			{2, Error, "Missing endif for this if block.", CheckUnclosedBlock},
		}},
		{"a label in a block nested in one that never closes yields", "goto in\nfor i = 1 to 2\nif a then\nin:\nendif", []Finding{
			{2, Error, "Missing next for this for block.", CheckUnclosedBlock},
		}},

		// Quirk 71: a jump back lands on the first copy of a repeated label.
		// The ways out keep quirk 72 silent.
		{"a jump back passes over a nearer copy", "a:\ngoto out\na:\ngoto a\nout:", []Finding{misread(4, "a", 1, 3)}},
		{"the nearest copy before the goto is named", "a:\ngoto out\na:\na:\ngoto a\nout:", []Finding{misread(5, "a", 1, 4)}},
		{"a jump back from inside a block", "a:\ngoto out\na:\nif x then\ngoto a\nendif\nout:", []Finding{misread(5, "a", 1, 3)}},
		{"forward jumps to repeated labels", "goto a\na:\ngoto a\na:", nil},
		{"a single copy before a jump back", "a:\ngoto out\ngoto a\nout:", nil},
		{"a nearer copy inside a block is not a top-level copy", "a:\ngoto out\nif x then\na:\nendif\ngoto a\nout:", nil},
		// Quirk 72: a top-level jump back with no goto in between.
		{"a jump back to the line before", "ready:\ngoto ready", []Finding{noWayOut(2, "ready", 1)}},
		{"a jump back over blocks with no goto", "top:\nif a then\nx = 1\nendif\nfor i = 1 to 2\nnext i\ngoto top", []Finding{noWayOut(7, "top", 1)}},
		{"a goto with no destination sets no way out", "top:\ngoto\ngoto top", []Finding{
			{2, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto},
			noWayOut(3, "top", 1),
		}},
		{"a jump back with an exit between", "top:\nif a then\ngoto out\nendif\ngoto top\nout:", nil},
		{"a jump back inside an if", "top:\nif a then\ngoto top\nendif", nil},
		{"a jump back inside a loop body", "top:\nfor i = 1 to 2\ngoto top\nnext i", nil},
		{"a jump back that never runs", "goto end\ntop:\ngoto top\nend:", nil},
		{"a jump back that lands on a repeated label", "a:\na:\ngoto a", []Finding{misread(3, "a", 1, 2), noWayOut(3, "a", 1)}},
		{"a copy after the jump is not passed over", "a:\ngoto out\nif x then\ngoto a\nendif\nout:\na:", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, Options{})
			checkFindings(t, got, tt.want)
		})
	}
}
