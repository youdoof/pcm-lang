package main_test

import (
	"fmt"
	"testing"
)

func advisory(path string, line int, name string) string {
	return fmt.Sprintf("%s:%d: advisory: This script may read %s before assigning it. Check that a value is available when this line runs. [external-parameter-read]\n", path, line, name)
}

func stopNote(path string, line int) string {
	return fmt.Sprintf("%s: note: External-parameter analysis did not check the statement at line %d; reads there may be missed.\n", path, line)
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
	// Indexed access is read as written: a literal-index write registers its
	// indexed name, an unmatched literal-index read is a may-read named as
	// written, and a read with an expression index gets the per-stop note
	// while coverage continues past it.
	dir := t.TempDir()
	writeScript(t, dir, "indexed", `counts[writeSlot + 1] = counts[readSlot] + input
message(counts, counts[3])
writeSlot = 4
counts[writeSlot] = 5
`)

	checkRun(t, dir, []string{"--external-params", "indexed"},
		advisory("indexed", 1, "writeSlot")+advisory("indexed", 1, "readSlot")+
			advisory("indexed", 1, "input")+advisory("indexed", 2, "counts")+
			advisory("indexed", 2, "counts[3]"), "", 0)
}

func TestLintExternalParametersIndexedReadAdvisory(t *testing.T) {
	// The advisory names the indexed text exactly as written: a read under a
	// literal index nothing wrote is a may-read, and the read of the key a
	// literal-index write registered stays quiet.
	dir := t.TempDir()
	writeScript(t, dir, "indexed-read", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nPX[2] = 5\nx = PX[9]\ny = PX[2]\n")
	checkRun(t, dir, []string{"--external-params", "indexed-read"},
		advisory("indexed-read", 3, "PX[9]"), "", 0)
}

func TestLintExternalParametersLiteralIndexKeyedByValue(t *testing.T) {
	// A literal index keys its element by the number rounded down, so the
	// writes under 02 and -1 are the elements read as 2 and -0.5; a miss
	// still names the indexed text as written.
	dir := t.TempDir()
	writeScript(t, dir, "index-value", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nPX[02] = 5\nPX[-1] = 5\nx = PX[2] + PX[-0.5]\ny = PX[-1.5]\n")
	checkRun(t, dir, []string{"--external-params", "index-value"},
		advisory("index-value", 5, "PX[-1.5]"), "", 0)
}

func TestLintExternalParametersExpressionIndexNote(t *testing.T) {
	// A read whose index is an expression cannot be resolved to a key: the
	// read itself is not reported and the per-stop note it once earned is
	// gone, while the statements after it keep their own coverage.
	dir := t.TempDir()
	writeScript(t, dir, "indexed-expression", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\ncounts[2] = 1\nx = counts[slot]\ny = after\n")
	checkRun(t, dir, []string{"--external-params", "indexed-expression"},
		advisory("indexed-expression", 3, "slot")+advisory("indexed-expression", 4, "after"), "", 0)
}

func TestLintExternalParametersStringIndexGetsNoStopNote(t *testing.T) {
	// A read whose index is a string literal already earns the
	// string-literal-as-index error, which names the broken access and its
	// fix; the advisory adds no per-stop note on that line. Coverage still
	// continues past it: the later line keeps its own advisory.
	dir := t.TempDir()
	writeScript(t, dir, "string-index", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nPX[2] = 1\nx = PX[\"a\"]\ny = after\n")
	checkRun(t, dir, []string{"--external-params", "string-index"},
		"string-index:3: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n"+
			advisory("string-index", 4, "after"), "", 1)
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
		advisory("opaque", 1, "before")+advisory("opaque", 1, "inside")+stopNote("opaque", 1)+
			advisory("script", 1, "nested")+advisory("script", 1, "nextArgument")+
			advisory("script", 2, "scriptPath")+advisory("script", 2, "language")+stopNote("script", 2)+
			"wrong-case:1: error: MESSAGE is not a PCM function name, and PCM names are case-sensitive. Write the function as message. [miscased-function]\n"+
			advisory("wrong-case", 1, "arg")+stopNote("wrong-case", 1), "", 1)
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

	defaultFinding := "blocks:5: error: Missing endif for this if block. [unclosed-block]\n" +
		"cut-string:2: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n" +
		// bad-call line 2's call carries an empty argument, so the line
		// forms no expression: quirk 37's value-slot error reports it.
		"bad-call:2: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"
	// The cut at the first // leaves the middle call's string open, so the
	// line is unterminated and its read goes unchecked behind a stop note.
	checkRun(t, dir, []string{"blocks", "cut-string", "bad-call"}, defaultFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "blocks", "cut-string", "bad-call"},
		advisory("blocks", 1, "initial")+advisory("blocks", 2, "low")+
			advisory("blocks", 2, "high")+advisory("blocks", 3, "inLoop")+
			"blocks:5: error: Missing endif for this if block. [unclosed-block]\n"+stopNote("blocks", 5)+
			advisory("cut-string", 1, "initial")+"cut-string:2: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n"+
			advisory("cut-string", 3, "later")+stopNote("cut-string", 2)+
			advisory("bad-call", 1, "initial")+
			"bad-call:2: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			advisory("bad-call", 3, "later")+
			stopNote("bad-call", 2), "", 1)
}

func TestLintExternalParametersSkipsUnsupportedStatements(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "skips", `message(first)
brokenOne =
skipped = oops no
message(skipped)
unknownStatement x
message(after)
`)
	checkRun(t, dir, []string{"skips"},
		// The degraded lines the advisory skips draw quirk 37's value-slot
		// errors too: an empty value, a value that is not one expression,
		// and a line that forms no expression at all.
		"skips:2: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]\n"+
			"skips:3: error: The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression. [malformed-value]\n"+
			"skips:5: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n", "", 1)
	checkRun(t, dir, []string{"--external-params", "skips"},
		advisory("skips", 1, "first")+
			"skips:2: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]\n"+
			"skips:3: error: The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression. [malformed-value]\n"+
			advisory("skips", 4, "skipped")+
			"skips:5: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			advisory("skips", 6, "after")+
			stopNote("skips", 2)+stopNote("skips", 3)+stopNote("skips", 5), "", 1)
}
