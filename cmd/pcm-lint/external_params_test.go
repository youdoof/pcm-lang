package main_test

import (
	"fmt"
	"testing"
)

const incompleteNote = ": note: External-parameter analysis was incomplete; some reads may not have been checked.\n"

func advisory(path string, line int, name string) string {
	return fmt.Sprintf("%s:%d: advisory: This script may read %s before assigning it. Check that a value is available when this line runs.\n", path, line, name)
}

func TestLintExternalParametersOptIn(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "job", "\n// physical line\nmessage(sampleCount)\nsampleCount = 1\nmessage(sampleCount)\n")
	writeScript(t, dir, "--external-params", "message(sampleCount)")
	checkRun(t, dir, []string{"job"}, "", "", 0)
	checkRun(t, dir, []string{"--external-params", "job"}, advisory("job", 3, "sampleCount"), "", 0)
	checkRun(t, dir, []string{"--", "--external-params"}, "", "", 0)
}

func TestLintExternalParametersShortFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "job", "\n// physical line\nmessage(sampleCount)\nsampleCount = 1\n")
	checkRun(t, dir, []string{"--external-params", "job"}, advisory("job", 3, "sampleCount"), "", 0)
	checkRun(t, dir, []string{"-e", "job"}, advisory("job", 3, "sampleCount"), "", 0)
}

func TestLintExternalParametersExpressions(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "expressions", `Sample = Sample + (-0.125 * (scale - 1)) / 2**3
message("Plate ""A""", Sample, sample, PI, FaLsE, TrUe)
ready = false and (low < 1) OR (not (high >= 2.5))
equal = (left == right) and (lower <= upper) and (a > b) and (c <> d)
message(ready, equal)
`)
	checkRun(t, dir, []string{"--external-params", "expressions"},
		advisory("expressions", 1, "Sample")+advisory("expressions", 1, "scale")+
			advisory("expressions", 2, "sample")+
			advisory("expressions", 3, "low")+advisory("expressions", 3, "high")+
			advisory("expressions", 4, "left")+advisory("expressions", 4, "right")+
			advisory("expressions", 4, "lower")+advisory("expressions", 4, "upper")+
			advisory("expressions", 4, "a")+advisory("expressions", 4, "b")+
			advisory("expressions", 4, "c")+advisory("expressions", 4, "d"), "", 0)
}

func TestLintExternalParametersIndexedAccess(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "indexed", `counts[writeSlot + 1] = counts[readSlot] + input
message(counts, counts[3])
writeSlot = 4
counts[writeSlot] = 5
`)

	checkRun(t, dir, []string{"--external-params", "indexed"},
		advisory("indexed", 1, "writeSlot")+advisory("indexed", 1, "readSlot")+
			advisory("indexed", 1, "input")+advisory("indexed", 2, "counts"), "", 0)
}

func TestLintExternalParametersOpaqueCalls(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "opaque", `result = message(before, clearParameter(inside), unreachable)
message(later)
`)
	writeScript(t, dir, "script", `message(message(nested), nextArgument)
runPCMFile(scriptPath, language)
message(afterScript)
`)
	writeScript(t, dir, "wrong-case", "MESSAGE(arg)\nmessage(later)\n")

	checkRun(t, dir, []string{"--external-params", "opaque", "script", "wrong-case"},
		advisory("opaque", 1, "before")+advisory("opaque", 1, "inside")+"opaque"+incompleteNote+
			advisory("script", 1, "nested")+advisory("script", 1, "nextArgument")+
			advisory("script", 2, "scriptPath")+advisory("script", 2, "language")+"script"+incompleteNote+
			advisory("wrong-case", 1, "arg")+"wrong-case"+incompleteNote, "", 0)
}

func TestLintExternalParametersCoverageAndDefaultFindings(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "blocks", `message(initial)
for index = low to high
message(inLoop)
next index
if mode then
message(inBranch)
`)
	writeScript(t, dir, "cut-string", "message(initial)\nmessage(unchecked, \"a//b\")\nmessage(later)\n")
	writeScript(t, dir, "bad-call", "message(initial)\nmessage(unchecked,)\nmessage(later)\n")

	defaultFinding := "blocks:5: error: Missing endif for this if block.\n"
	cutStringFinding := "cut-string:2: error: This string literal has no closing quote.\n"
	checkRun(t, dir, []string{"blocks", "cut-string", "bad-call"}, defaultFinding+cutStringFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "blocks", "cut-string", "bad-call"},
		advisory("blocks", 1, "initial")+defaultFinding+"blocks"+incompleteNote+
			advisory("cut-string", 1, "initial")+cutStringFinding+"cut-string"+incompleteNote+
			advisory("bad-call", 1, "initial")+"bad-call"+incompleteNote, "", 1)
}
