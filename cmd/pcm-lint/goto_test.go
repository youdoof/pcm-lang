package main_test

import "testing"

func TestLintExternalParametersSkipForGoto(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "jump", `message(sampleCount)
  GOTO packDone // jump to the label below
message(bypassed)
packDone:
message(after)
`)
	checkRun(t, dir, []string{"jump"}, "", "", 0)
	// The pending-marker walk replaces the whole-file skip: line 1 runs
	// before the jump, the bypassed line never executes, and the statements
	// after the label run again.
	checkRun(t, dir, []string{"--external-params", "jump"},
		advisory("jump", 1, "sampleCount")+advisory("jump", 5, "after"), "", 0)
}

func TestLintGotoCoverageWithDefaultFindingsAndOtherInputs(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "jump", `message(sampleCount)
clearParameter()
gotopackDone
gotoanotherMissingLabel
if ready then
`)
	writeScript(t, dir, "mentions", `// goto packDone
message("goto packDone", sampleCount)
message("ready") // goto packDone
`)

	defaultFinding := "jump:5: error: Missing endif for this if block. [unclosed-block]\n"
	checkRun(t, dir, []string{"jump", "mentions"}, defaultFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "jump", "mentions"},
		advisory("jump", 1, "sampleCount")+defaultFinding+stopNote("jump", 2)+
			advisory("mentions", 2, "sampleCount"), "", 1)
}

func TestLintBareGotoDoesNotSkipExternalParameters(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "bare", "message(sampleCount)\n  goto // no destination\n")
	// The bare goto earns quirk 21's warning as well as the advisory's
	// per-statement note.
	checkRun(t, dir, []string{"--external-params", "bare"},
		advisory("bare", 1, "sampleCount")+
			"bare:2: warning: A goto needs exactly one destination: a label name or a number. Write the destination after goto. [malformed-goto]\n", "", 0)
}

func TestLintExternalParametersContinuePastUnjumpedLabels(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "labels", `available = 1
done:
200
2offset=12
message(available, probeOffset)
`)
	checkRun(t, dir, []string{"--external-params", "labels"},
		"labels:4: error: This line is the jump label 2offset=12, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter. [assignment-shaped-label]\n"+
			advisory("labels", 5, "probeOffset"), "", 1)
}
