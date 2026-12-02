package main_test

import "testing"

func TestLintDigitLeadingAssignments(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "assignment.para", "// setup\r\n\r\n2offset = 12\r\noffset2 = 12\r\n2offset=12")
	checkRun(t, dir, []string{"assignment.para"},
		"assignment.para:3: error: Assignment target 2offset starts with a digit.\n", "", 1)
}

func TestLintDigitLeadingAssignmentsDistinguishCodeAndStrings(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `2offset[slot] = 12
2 offset = 12
2offset == 12
"2offset = 12"
message("Quoted ""2offset = 12""")
// 2offset = 12
2offset = "A//B"
2offset = // no value
`)
	checkRun(t, dir, []string{"quiet"}, "", "", 0)

	writeScript(t, dir, "spaced", `2offset= 12
3offset =12
4offset = "A""=B" // quoted equals
`)
	checkRun(t, dir, []string{"spaced"},
		"spaced:1: error: Assignment target 2offset starts with a digit.\n"+
			"spaced:2: error: Assignment target 3offset starts with a digit.\n"+
			"spaced:3: error: Assignment target 4offset starts with a digit.\n", "", 1)
}

func TestLintDigitLeadingAssignmentWithAmbiguousBlocks(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "crossed", `if ready then
for bin = 1 to 2
2offset = 12
endif
next Bin
`)
	checkRun(t, dir, []string{"crossed"},
		"crossed:3: error: Assignment target 2offset starts with a digit.\n", "", 1)
}
