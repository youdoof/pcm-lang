package main_test

import "testing"

const skippedGotoNote = ": note: External-parameter analysis was skipped because the script contains goto.\n"

func TestLintExternalParametersSkipForGoto(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "jump", `message(sampleCount)
  GOTO packDone // jump to the label below
message(bypassed)
packDone:
message(after)
`)
	checkRun(t, dir, []string{"jump"}, "", "", 0)
	checkRun(t, dir, []string{"--external-params", "jump"}, "jump"+skippedGotoNote, "", 0)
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

	defaultFinding := "jump:5: error: Missing endif for this if block.\n"
	checkRun(t, dir, []string{"jump", "mentions"}, defaultFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "jump", "mentions"},
		defaultFinding+"jump"+skippedGotoNote+advisory("mentions", 2, "sampleCount"), "", 1)
}

func TestLintBareGotoDoesNotSkipExternalParameters(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "bare", "message(sampleCount)\n  goto // no destination\n")
	checkRun(t, dir, []string{"--external-params", "bare"},
		advisory("bare", 1, "sampleCount")+"bare"+incompleteNote, "", 0)
}

func TestLintExternalParametersContinuePastUnjumpedLabels(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "labels", `available = 1
done:
200
2offset=12
message(available, probeOffset)
`)
	checkRun(t, dir, []string{"--external-params", "labels"}, advisory("labels", 5, "probeOffset"), "", 0)
}
