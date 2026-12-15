package main_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

const usageHeaderText = `Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...

pcm-lint parses the PCM script into a syntax tree and evaluates its checks over the tree, printing each finding as "path:line: kind: message". Only error findings give exit status 1; warnings, advisories, and notes never do.

Options:
  --external-params, -e
        Run the external-parameter advisory: report bare reads of external parameters — parameters the script reads but does not assign — which the default checks never report. The advisory follows the script's executed paths: statements a pending goto suppresses never run, so they are not checked. One note names each statement the advisory could not check.
  --extra-warnings, -x
        Turn on the extra warning checks: checks that may fire on correct scripts, so they stay off by default.
  --verbose, -v
        Print coverage notes after each file's findings: the content lines read and skipped for unclosed quoting, blocks paired by kind and dropped as uncertain, and, when nothing in a non-empty file was recognized, a note saying so. The notes never change a finding, its order, or the exit status.
  --help, -h
        Print this usage text and exit.
  --version
        Print the version and exit: the release tag for a release build, dev for a local build.
  --
        End the options, so a file name after it may start with a dash.

Default checks (always on):
  missing block terminator (error) — a recognized block never reaches its closing keyword.
  for/next index mismatch (error) — the name after next differs from the index in the for header.
  unclosed function definition (error) — a defineFunctionStart line has no later defineFunctionEnd to close its definition.
  function end inside a block (warning) — the only defineFunctionEnd after a defineFunctionStart sits inside a block the definition's body holds, not on the definition's own level.
  malformed next closer (error) — a for block closes with a bare next, so the loop variable is lost and the run aborts, or with a tail after next that is not a single index name, so the index name is broken.
  malformed block header (error) — an if line with text after its then or with no condition before then, a selectCase without a test expression, or a bare until; other malformed-looking headers stay silent.
  malformed for header (error) — the for header's split leaves no to, no index name and =, or a start, end or step value that is empty or not one expression.
  malformed condition (error) — an if condition, an until condition or a selectCase test is not one expression, such as an operator with nothing on one side or two operands with no operator between them.
  text after a block word (error) — an else, endif, or repeat line carries text after its keyword, where the documented form writes the keyword alone on its line; the text is not judged as an expression.
  caseElse without case (error) — only the default branch can run, because no case precedes caseElse.
  case structure (error) — a branch after caseElse can never run; caseElse carries no text; a case has no match list; a selection has no case branch; a statement sits directly under a selectCase; a case has no open selectCase.
  reversed case range (error) — a case range is written from the higher value to the lower one, where ranges run from lower to higher.
  duplicate case value (warning) — a literal value an earlier case in the same selection already matches; cases are tried in order and only the first match runs.
  case comparison without is (error) — a case match starts with a comparison operator but has no is, where the documented comparison in a case is written with is, as in is >= 5.
  quoted comma in a case list (warning) — quoted text in a case's match list holds a comma, which separates two matches when quoted characters are counted; put the text in a parameter before the selectCase.
  stray or wrong-kind closer (error) — a closer or branch keyword closes no open block, or closes a block of another kind; the parsed nesting names both sides.
  elseif line (error) — PCM has no elseif; the documented alternative branch nests an if inside else.
  miscased if word (warning) — else, endif or then is spelled in another case; only the lower-case words split, close or end the condition, so an ENDIF closes nothing, an ELSE starts no branch, and a Then is read as part of the condition.
  bare non-Boolean condition (error) — the condition is one bare literal, a number or quoted text, which cannot be a Boolean test.
  single = in a condition (error) — the condition compares with a single =; PCM requires == for equality, so the line cannot compare as written.
  goto without one destination (warning) — a goto carries no destination or more than one, where the documented form is goto followed by exactly one destination.
  goto with no label (error) — a goto names a destination that no label in the script spells exactly, case and leading zeros included.
  goto to a label in a block (warning) — every label with the goto's destination sits inside a block the jump cannot reach: a jump finds a label after it in its own block or an enclosing one, or at the top level.
  goto misread by a repeated label (warning) — a goto back to an earlier label lands on the first top-level label with that text, not on a nearer copy written between it and the goto.
  backward goto with no way out (warning) — a top-level goto jumps back to an earlier top-level label with no other goto between them, so nothing can leave the lines in between.
  goto out of a repeat body (warning) — a goto inside a repeat body names a label outside it; until is still tested after each pass while the jump skips the body, so the loop never ends unless its condition is already true.
  digit-leading assignment target (error) — the assignment target, plain or before its brackets, starts with a digit, which is not a valid parameter name.
  two-name assignment target (error) — two names stand where one assignment target belongs, so nothing is assigned.
  invalid assignment target (error) — the assignment target starts with a digit and carries more names, so nothing is assigned; use a single parameter name as the target.
  signed assignment target (error) — the assignment target carries a + or - outside its index, which every expression reads as an operator, so no line can read a parameter by that name.
  malformed value expression (error) — an assignment's value is missing or not a well-formed expression, or a command line forms no expression; write one expression in the slot.
  first-= split (error) — the linter splits a command line at its first =: a statement-level ==, >= or <= reads as an assignment, not a comparison; a second = leaves the value no expression; a quote or ( before the = makes the line one expression, not an assignment.
  merged operator characters (error) — two operator characters written together spell no PCM operator, such as *- in 2*-3 or ><; an operator glued before the assignment = is a compound assignment PCM does not have, and *, /, < or > glued after it starts the value with an operator.
  decimal comma (error) — a number is written with a comma, such as 12,5; a PCM number takes a period as its decimal separator, and commas separate only a call's arguments.
  unterminated string literal (error) — the line's quotes do not close; the line gets this check alone, because its tokens cannot be recognized reliably.
  string literal as index (error) — the brackets of an indexed access hold quoted text instead of a number.
  fractional literal index (warning) — the brackets of an indexed access hold a fractional number, where the documented index is an integer literal or a parameter with an integer value.
  unbalanced group (error) — the line leaves a "(" or "[" unclosed; add the missing closing parenthesis or bracket where the expression ends.
  quoted bracket in a group (warning) — quoted text inside a group holds a bracket of the group's own kind that leaves the group unbalanced when quoted characters are counted; put the text in a parameter on its own line.
  unknown function name (error) — a call names no function in the builtin catalog; for a name the catalog page records as a near miss, or one the script defines with defineFunctionStart, the message names the fix.
  miscased function name (error) — a call spells a catalog function in another case; PCM names are case-sensitive.
  step 0 (warning) — the for header carries the literal step value 0, which adds nothing to the index.
  loop index reassigned (warning) — the body assigns the loop index; the linter cannot verify how that changes the iteration.
  for-header split (warning) — the for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written.
  quoted Boolean (warning) — the assigned value is quoted text, so the parameter holds the text "true" or "false" instead of the unquoted Boolean.
  comparison with unparenthesized + or - (warning) — a comparison and a binary + or - share one parenthesis group, so the grouping is ambiguous.

Extra checks, on with --extra-warnings:
  case-twin names (warning) — a name differs only in case from an earlier one, so the two spellings define separate parameters.
  and/or mixing (warning) — and and or share one parenthesis group, so the grouping is ambiguous.
  chained ** (warning) — two ** operators share one parenthesis group; the linter reads the chain from left to right.
  keyword-prefix name (warning) — an assignment target's name starts with the spelling of a statement keyword.
  keyword used as a name (warning) — the line leads with a keyword followed by =: a statement keyword is read as its statement, not an assignment; a closing word such as case or until, outside a block of its own kind, assigns a name the same line inside that block would read as the keyword.
  surplus closer (warning) — a closing parenthesis or bracket on the line closes nothing.

The repository's linter guide (docs/lint.md) describes every check with examples.
`

func TestLintExtraWarningsFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "job", "message(sampleCount)\n")
	// -x is accepted, leaves the default checks unchanged, and does not
	// enable the external-parameter advisory.
	checkRun(t, dir, []string{"-x", "job"}, "", "", 0)
	checkRun(t, dir, []string{"--extra-warnings", "job"}, "", "", 0)
	// -x combines with the external-params flag.
	checkRun(t, dir, []string{"-x", "--external-params", "job"}, advisory("job", 1, "sampleCount"), "", 0)
}

func TestLintHelpAfterEndOfOptions(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "-h", "message(\"ready\")")
	checkRun(t, dir, []string{"--", "-h"}, "", "", 0)
}

func TestLintShortOptionRejections(t *testing.T) {
	dir := t.TempDir()
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...\n"
	// Short forms are plain aliases: combined forms are not supported.
	checkRun(t, dir, []string{"-ex"}, "", "Unknown option \"-ex\".\n"+usageLineText, 2)
	// An unknown option reports usage on stderr even when -h follows it.
	checkRun(t, dir, []string{"--bad", "-h"}, "", "Unknown option \"--bad\".\n"+usageLineText, 2)
}

func TestLintHelpFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "later.txt", "if ready then\n")
	checkRun(t, dir, []string{"--help"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h", "later.txt"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h", "--bad"}, usageHeaderText, "", 0)
}

func TestLintVersionFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "later.txt", "if ready then\n")
	// An unstamped build reports dev.
	checkRun(t, dir, []string{"--version"}, "pcm-lint dev\n", "", 0)
	// Like --help, it ends the run before any file is read.
	checkRun(t, dir, []string{"--version", "later.txt"}, "pcm-lint dev\n", "", 0)
	checkRun(t, dir, []string{"-x", "--version", "--bad"}, "pcm-lint dev\n", "", 0)
	// The first of --help and --version wins.
	checkRun(t, dir, []string{"--help", "--version"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"--version", "--help"}, "pcm-lint dev\n", "", 0)
	// It has no short form, and after -- it is a file name.
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...\n"
	checkRun(t, dir, []string{"-V"}, "", "Unknown option \"-V\".\n"+usageLineText, 2)
	checkRun(t, dir, []string{"--", "--version"}, "", "--version: error: Cannot read file: file not found.\n", 2)
}

func TestLintVersionStamped(t *testing.T) {
	stamped := filepath.Join(t.TempDir(), "pcm-lint-stamped")
	if runtime.GOOS == "windows" {
		stamped += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X main.version=v9.8.7", "-o", stamped, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("stamped build: %v\n%s", err, out)
	}
	out, err := exec.Command(stamped, "--version").Output()
	if err != nil {
		t.Fatalf("run stamped build: %v", err)
	}
	if got, want := string(out), "pcm-lint v9.8.7\n"; got != want {
		t.Errorf("stamped --version = %q, want %q", got, want)
	}
}
