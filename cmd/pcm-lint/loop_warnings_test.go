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
	checkRun(t, dir, []string{"quiet"}, "", "", 0)
}
