package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// errFinding builds one expected default-check error line, matching the
// shipped output format "path:line: kind: message".
func errFinding(path string, line int, message, check string) string {
	return fmt.Sprintf("%s:%d: error: %s [%s]\n", path, line, message, check)
}

// neverRunsNote builds the second note form for an index name that starts
// with to: one note per loop the analysis could not check because the
// linter's header split leaves its start value empty.
func neverRunsNote(path string, line int) string {
	return fmt.Sprintf("%s: note: External-parameter analysis did not check the body of the loop at line %d; the linter's header split leaves its start value empty.\n", path, line)
}

// TestValidationWholeFileDefaultChecks pins the small-scale equivalent of the
// real-script observation: default checks cover a whole short file, so a
// message call early passes silently and a default-check error late in the
// same file is still reported.
func TestValidationWholeFileDefaultChecks(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "whole", "message(\"step one\")\nsum = 1\n2offset = 5\n")
	checkRun(t, dir, []string{"whole"},
		errFinding("whole", 3, "The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", "digit-led-target"), "", 1)
}

// TestValidationSkipAndContinue pins the per-stop note contract: the advisory
// skips several unsupported statements in one file, keeps going, and emits one
// note per stop in line order, each naming its line.
func TestValidationSkipAndContinue(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "skips", "first = 1\nbrokenOne =\nskipped = oops no\nmessage(skipped)\nunknownStatement x\nmessage(after)\n")
	// The broken value slots draw quirk 37's errors on their own lines.
	checkRun(t, dir, []string{"skips"},
		"skips:2: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]\n"+
			"skips:3: error: The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression. [malformed-value]\n"+
			"skips:5: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n", "", 1)
	checkRun(t, dir, []string{"-e", "skips"},
		"skips:2: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]\n"+
			"skips:3: error: The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression. [malformed-value]\n"+
			advisory("skips", 4, "skipped")+
			"skips:5: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			advisory("skips", 6, "after")+
			stopNote("skips", 2)+stopNote("skips", 3)+stopNote("skips", 5), "", 1)
}

// TestValidationNeverRunsLoopNote pins the second note form: a for header the
// linter's to/step split empties marks the loop's body as unchecked, and
// the header draws quirk 5's default warning, which speaks for the header's
// reads as written: the advisory checks none of them.
func TestValidationNeverRunsLoopNote(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "never", "for tool = lowLimit to 8\n    message(inLoop)\nnext tool\n")
	checkRun(t, dir, []string{"-e", "never"},
		"never:1: warning: This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling. [for-header-split]\n"+
			neverRunsNote("never", 1), "", 0)
}

// TestValidationEOFEdges pins report-then-exit behavior at the end of a file:
// unclosed for and if blocks at and near the last line are reported and the
// error exit status is kept.
func TestValidationEOFEdges(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "for-last", "for bin = 1 to 2\n")
	writeScript(t, dir, "if-last", "if ready then\n")
	writeScript(t, dir, "if-near", "if ready then\nmessage(last)\n")
	checkRun(t, dir, []string{"if-last", "for-last", "if-near"},
		errFinding("if-last", 1, "Missing endif for this if block.", "unclosed-block")+
			errFinding("for-last", 1, "Missing next for this for block.", "unclosed-block")+
			errFinding("if-near", 1, "Missing endif for this if block.", "unclosed-block"), "", 1)
	// The advisory reaches the unclosed for block too: the shipped
	// missing-next error stands, no coverage note is added, and the run
	// keeps its error exit status instead of panicking.
	checkRun(t, dir, []string{"-e", "for-last"},
		errFinding("for-last", 1, "Missing next for this for block.", "unclosed-block"), "", 1)
}

// TestValidationFindingOrdering pins a short file that produces twenty-nine
// findings: they come out in line order, files are processed in argument
// order, and the error findings keep the exit status at 1. Every kind from the
// default checks appears: A1, A2, A3, A4, A5, A6, A7, A8 (all three forms),
// A11, A12, missing terminators, and a for/next index mismatch.
func TestValidationFindingOrdering(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "many", strings.Join([]string{
		`message("a//b`,     // A1 unterminated string
		`if ready then go`,  // A8 text after then; unclosed
		`selectCase`,        // A8 selectCase without test
		`until`,             // A8 until without condition
		`selectCase sample`, // opens the select for A7
		`caseElse`,          // A7 no case precedes
		`endSelect`,
		`a b = 1`,                 // A2 two-name target
		`2offset[1] = 3`,          // A12 digit-leading indexed target
		`counts["2"] = 1`,         // A3 string-literal index
		`total = (1 + 2`,          // A4 unbalanced parentheses
		`for bin = 1 to 2 step 0`, // A5 step 0; closed by next other below
		`bin = 2`,                 // A6 loop index reassigned
		`next other`,              // for/next index mismatch
		`3gamma = 1`,              // shipped digit-leading target
		`flag = "true"`,           // A11 quoted Boolean
		`message("z//y`,           // A1 again
		`product = (2 * 3`,        // A4 again
		`values["1"] = 2`,         // A3 again
		`if mode then`,            // unclosed if
		`repeat`,                  // unclosed repeat
		`for num = 1 to 5 step 0`, // A5 again; unclosed, so also missing next
		`alpha beta = 1`,          // A2 again
		`5delta[2] = 4`,           // A12 again
		`selectCase sample2`,      // opens the second select for A7
		`caseElse`,                // A7 again
		`endSelect`,
		`switch = "TRUE"`,    // A11 again, different casing
		`selectCase`,         // A8 bare selectCase again
		`counts2["9"] = 8`,   // A3 again
		`remainder = (7 - 1`, // A4 again
		`6epsilon[0] = 2`,    // A12 again
	}, "\n")+"\n")

	want := errFinding("many", 1, "This string literal has no closing quote.", "unterminated-string") +
		errFinding("many", 2, "Missing endif for this if block.", "unclosed-block") +
		errFinding("many", 2, "This if line has text after then. Move it to its own line inside the block.", "malformed-block-header") +
		errFinding("many", 3, "The selectCase statement is missing its test expression.", "malformed-block-header") +
		errFinding("many", 4, "The until statement is missing its condition.", "malformed-block-header") +
		errFinding("many", 4, "This until closes the selectCase block opened at line 3. Close each block with its own closing keyword.", "stray-closer") +
		errFinding("many", 5, "This selection has no case branch, so only its caseElse can run. Add at least one case.", "case-structure") +
		errFinding("many", 6, "No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.", "case-else-without-case") +
		errFinding("many", 8, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", "two-name-target") +
		errFinding("many", 9, "The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", "digit-led-target") +
		errFinding("many", 10, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes.", "string-index") +
		errFinding("many", 11, "A closing parenthesis or bracket is missing on this line. Add it where the expression ends.", "unbalanced-group") +
		warning("many", 12, "step 0 adds nothing to the index. Use a nonzero step.", "zero-step") +
		warning("many", 13, "The loop index bin is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", "loop-index-reassigned") +
		errFinding("many", 14, "Expected index bin after next to match this for block.", "next-index-mismatch") +
		errFinding("many", 15, "The assignment target 3gamma is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", "digit-led-target") +
		warning("many", 16, `The parameter holds the text "true", not a Boolean. Use true or false without quotes.`, "quoted-boolean") +
		errFinding("many", 17, "This string literal has no closing quote.", "unterminated-string") +
		errFinding("many", 18, "A closing parenthesis or bracket is missing on this line. Add it where the expression ends.", "unbalanced-group") +
		errFinding("many", 19, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes.", "string-index") +
		errFinding("many", 20, "Missing endif for this if block.", "unclosed-block") +
		errFinding("many", 21, "Missing until for this repeat block.", "unclosed-block") +
		errFinding("many", 22, "Missing next for this for block.", "unclosed-block") +
		warning("many", 22, "step 0 adds nothing to the index. Use a nonzero step.", "zero-step") +
		errFinding("many", 23, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", "two-name-target") +
		errFinding("many", 24, "The assignment target 5delta is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", "digit-led-target") +
		errFinding("many", 25, "This selection has no case branch, so only its caseElse can run. Add at least one case.", "case-structure") +
		errFinding("many", 26, "No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.", "case-else-without-case") +
		warning("many", 28, `The parameter holds the text "TRUE", not a Boolean. Use true or false without quotes.`, "quoted-boolean") +
		errFinding("many", 29, "The selectCase statement is missing its test expression.", "malformed-block-header") +
		errFinding("many", 30, "This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch.", "case-structure") +
		errFinding("many", 30, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes.", "string-index") +
		errFinding("many", 31, "This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch.", "case-structure") +
		errFinding("many", 31, "A closing parenthesis or bracket is missing on this line. Add it where the expression ends.", "unbalanced-group") +
		errFinding("many", 32, "This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch.", "case-structure") +
		errFinding("many", 32, "The assignment target 6epsilon is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", "digit-led-target")

	checkRun(t, dir, []string{"many"}, want, "", 1)

	// Files are processed in argument order: a clean file before many stays
	// silent, and many's findings still follow in line order after it.
	writeScript(t, dir, "clean", "message(\"done\")\nclean = 1\n")
	checkRun(t, dir, []string{"clean", "many"}, want, "", 1)
}
