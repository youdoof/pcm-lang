package main_test

import (
	"fmt"
	"testing"
)

func warning(path string, line int, message string) string {
	return fmt.Sprintf("%s:%d: warning: %s\n", path, line, message)
}

func TestLintStepZeroWarns(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "step-zero.para", "for bin = 2 to 8 step 0\nmessage(bin)\nnext bin\n")
	checkRun(t, dir, []string{"step-zero.para"},
		warning("step-zero.para", 1, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."), "", 0)
}

func TestLintStepZeroKeywordCasing(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "cased", "FOR bin = 2 TO 8 STEP 0\nnext bin\n")
	checkRun(t, dir, []string{"cased"},
		warning("cased", 1, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."), "", 0)
}

func TestLintStepZeroWarnsWithoutCloser(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "unclosed", "for bin = 2 to 8 step 0\nmessage(bin)\n")
	checkRun(t, dir, []string{"unclosed"},
		"unclosed:1: error: Missing next for this for block.\n"+
			warning("unclosed", 1, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."), "", 1)
}

func TestLintStepZeroNearMisses(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `for bin = 2 to 8 step 1
next bin
for bin = 2 to 8 step -1
next bin
for bin = 2 to 8 step count
next bin
for bin = 2 to 8 step "0"
next bin
for bin = 2 step 0
next bin
`)
	// The last header, `for bin = 2 step 0`, has no to, so the parser
	// degrades it and the guide keeps the header shape silent (quirk 20) —
	// but the tree pairs the loop with its next, and the literal step 0 is
	// quirk 9's warning either way.
	checkRun(t, dir, []string{"quiet"},
		warning("quiet", 9, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."), "", 0)
}

func TestLintLoopIndexReassignedInBody(t *testing.T) {
	message := "The loop index bin is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."
	dir := t.TempDir()
	writeScript(t, dir, "reassign.para", "for bin = 2 to 8\nbin = bin + 1\nnext bin\n")
	checkRun(t, dir, []string{"reassign.para"}, warning("reassign.para", 2, message), "", 0)

	writeScript(t, dir, "twice", "for bin = 2 to 8\nbin = 0\nbin = bin + step\nnext bin\n")
	checkRun(t, dir, []string{"twice"},
		warning("twice", 2, message)+warning("twice", 3, message), "", 0)
}

func TestLintLoopIndexReassignmentNearMisses(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `for bin = 2 to 8
count = bin + 1
Bin = 3
bin[1] = 5
if bin == 3 then
endif
next bin
`)
	checkRun(t, dir, []string{"quiet"}, "", "", 0)

	// An unclosed loop still has a subtree, so the body's reassignment
	// reports alongside the missing-terminator error.
	writeScript(t, dir, "unpaired", "for bin = 2 to 8\nbin = 0\n// next bin\n")
	checkRun(t, dir, []string{"unpaired"},
		"unpaired:1: error: Missing next for this for block.\n"+
			warning("unpaired", 2, "The loop index bin is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."), "", 1)

	// An unrecognizable index leaves the header unreliable.
	writeScript(t, dir, "unrecognizable", "for bin[slot] = 2 to 8\nbin = 0\nnext other\n")
	checkRun(t, dir, []string{"unrecognizable"}, "", "", 0)
}

func TestLintLoopIndexReassignmentNestedLoops(t *testing.T) {
	dir := t.TempDir()
	inner := "The loop index bin is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."
	writeScript(t, dir, "nested", `for row = 1 to 3
for bin = 2 to 8
bin = bin + 1
next bin
row = row + 1
next row
`)
	checkRun(t, dir, []string{"nested"},
		warning("nested", 3, inner)+
			warning("nested", 5, "The loop index row is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."), "", 0)
}
