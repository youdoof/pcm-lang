package main_test

import "testing"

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
		warning("booleans", 1, `The parameter holds the text "true", not a Boolean. Use true or false without quotes.`, "quoted-boolean")+
			warning("booleans", 2, `The parameter holds the text "FALSE", not a Boolean. Use true or false without quotes.`, "quoted-boolean")+
			warning("booleans", 3, `The parameter holds the text "True", not a Boolean. Use true or false without quotes.`, "quoted-boolean"), "", 0)
}

func TestLintWarningDoesNotAffectExitStatus(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "mixed", "flag = \"true\"\n2offset = 12\n")
	checkRun(t, dir, []string{"mixed"},
		warning("mixed", 1, `The parameter holds the text "true", not a Boolean. Use true or false without quotes.`, "quoted-boolean")+
			"mixed:2: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n", "", 1)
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
		"two-names:1: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target. [two-name-target]\n"+
			"two-names:2: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target. [two-name-target]\n"+
			// Line 6 splits at its first =, inside ==, so its target is
			// the two names (quirk 42).
			"two-names:6: error: The linter splits this line at its first =, inside ==, so the assignment target is probe offset, which is not a parameter name. Use == only in a condition. [first-equals-split]\n"+
			"two-names:11: error: This case has no open selectCase. Remove it or add the selectCase it belongs to. [stray-closer]\n"+
			"two-names:12: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n"+
			"two-names:12: error: This condition uses a single = where PCM compares with ==. Replace = with ==. [single-equals-in-condition]\n", "", 1)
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
		"indexed-targets:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"indexed-targets:2: error: The assignment target 2Offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"indexed-targets:3: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			// Line 5 reads the digit-led name in its value, not as a target.
			"indexed-targets:5: error: The operand 2offset starts with a digit, so it is not a parameter name. Write a number as digits with at most one decimal point, and start a parameter name with a letter. [digit-led-operand]\n"+
			// Line 6 splits at its first =, inside == (quirk 42).
			"indexed-targets:6: error: The linter splits this line at its first =, inside ==, so the assignment target is 2offset[1], which is not a parameter name. Use == only in a condition. [first-equals-split]\n"+
			// Line 7 is one blank-free digit-led token: a jump label (quirk 93).
			"indexed-targets:7: error: This line is the jump label 2offset[1]=5, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter. [assignment-shaped-label]\n", "", 1)
}

// TestLintInvalidAssignmentTargets pins the check for an assignment target
// that is not one valid parameter name: a digit-leading first token with more
// tokens after it. The error fires once per offending line — the coupon's
// shape sits in a loop body and a downstream read follows, and the output
// still names the line once. The exempt and valid shapes stay quiet: a
// single-token digit line and a name: label, a statement head, a multi-token
// target led by a valid name, and genuine assignments.
func TestLintInvalidAssignmentTargets(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "invalid-targets", `for k = 1 to 2
5 KM = K * 10
next k
x = KM
2 offset = 12
done:
5=3
if ready = 1 then
endif
probe offset[1] = 2
offset2 = 12
`)
	checkRun(t, dir, []string{"invalid-targets"},
		"invalid-targets:2: error: The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target. [multi-token-target]\n"+
			"invalid-targets:5: error: The assignment target 2 offset is not a valid parameter name, so nothing is assigned. Use a single name as the target. [multi-token-target]\n"+
			"invalid-targets:7: error: This line is the jump label 5=3, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter. [assignment-shaped-label]\n"+
			"invalid-targets:8: error: This condition uses a single = where PCM compares with ==. Replace = with ==. [single-equals-in-condition]\n", "", 1)
}

func TestLintDigitLeadingAssignments(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "assignment.para", "// setup\r\n\r\n2offset = 12\r\noffset2 = 12\r\n2offset=12")
	checkRun(t, dir, []string{"assignment.para"},
		"assignment.para:3: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"assignment.para:5: error: This line is the jump label 2offset=12, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter. [assignment-shaped-label]\n", "", 1)
}

func TestLintDigitLeadingAssignmentsDistinguishCodeAndStrings(t *testing.T) {
	dir := t.TempDir()
	// A statement-level 2offset == 12 is quirk 42's split, pinned with the
	// indexed targets above; only text and comments stay quiet here.
	writeScript(t, dir, "quiet", `"2offset = 12"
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
		"spaced:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"spaced:2: error: The assignment target 3offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"spaced:3: error: The assignment target 4offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n", "", 1)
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
		"crossed:3: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]\n"+
			"crossed:4: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]\n"+
			"crossed:5: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]\n", "", 1)
}
