package main_test

import (
	"fmt"
	"testing"
)

func warning(path string, line int, message string) string {
	return fmt.Sprintf("%s:%d: warning: %s\n", path, line, message)
}

func TestLintQuotedBooleanAssignments(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "booleans", `flag = "true"
otherFlag = "FALSE"
flags[2] = "True"
plain = flag
unquoted = true
text = "TRUEish"
mixed = flag + "true"
message("true")
`)
	checkRun(t, dir, []string{"booleans"},
		warning("booleans", 1, `The parameter holds the text "true", not a Boolean. Use true or false without quotes.`)+
			warning("booleans", 2, `The parameter holds the text "FALSE", not a Boolean. Use true or false without quotes.`)+
			warning("booleans", 3, `The parameter holds the text "True", not a Boolean. Use true or false without quotes.`), "", 0)
}

func TestLintWarningDoesNotAffectExitStatus(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "mixed", "flag = \"true\"\n2offset = 12\n")
	checkRun(t, dir, []string{"mixed"},
		warning("mixed", 1, `The parameter holds the text "true", not a Boolean. Use true or false without quotes.`)+
			"mixed:2: error: Assignment target 2offset starts with a digit.\n", "", 1)
}

func TestLintTwoNameAssignmentTargets(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "two-names", `probe offset = 12
alpha beta gamma = 1
probeOffset = 12
for bin = 1 to 2
next bin
probe offset == 12
probe offset[1] = 2
probe offset =
x = 12
done:
case 1
until ready = 1
`)
	checkRun(t, dir, []string{"two-names"},
		"two-names:1: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.\n"+
			"two-names:2: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.\n", "", 1)
}

func TestLintDigitLeadingIndexedTargets(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "indexed-targets", `2offset[1] = 5
2Offset[slot] = 12
2offset [1] = 5
offset[2] = 5
x = 2offset[1]
2offset[1] == 5
2offset[1]=5
`)
	checkRun(t, dir, []string{"indexed-targets"},
		"indexed-targets:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.\n"+
			"indexed-targets:2: error: The assignment target 2Offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.\n"+
			"indexed-targets:3: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.\n", "", 1)
}

func TestLintDigitLeadingAssignments(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "assignment.para", "// setup\r\n\r\n2offset = 12\r\noffset2 = 12\r\n2offset=12")
	checkRun(t, dir, []string{"assignment.para"},
		"assignment.para:3: error: Assignment target 2offset starts with a digit.\n", "", 1)
}

func TestLintDigitLeadingAssignmentsDistinguishCodeAndStrings(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `2 offset = 12
2offset == 12
"2offset = 12"
message("Quoted ""2offset = 12""")
// 2offset = 12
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
