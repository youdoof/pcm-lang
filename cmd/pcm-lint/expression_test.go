package main_test

import (
	"fmt"
	"testing"
)

const unbalancedParenthesesMessage = "The parentheses on this line do not balance, so the expression is not evaluated. Close the parentheses."

const comparisonGroupingMessage = "PCM groups the comparison and the unparenthesized + or - on this line at one left-to-right level. Add parentheses around the operands."

func warning(path string, line int, message string) string {
	return fmt.Sprintf("%s:%d: warning: %s\n", path, line, message)
}

func TestLintUnbalancedParentheses(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "parens.para", "total = (a + 1\r\nopen = sin(0\r\nclosed = sin(0)\nflag = a + 1 < (b\n")
	checkRun(t, dir, []string{"parens.para"},
		"parens.para:1: error: "+unbalancedParenthesesMessage+"\n"+
			"parens.para:2: error: "+unbalancedParenthesesMessage+"\n"+
			"parens.para:4: error: "+unbalancedParenthesesMessage+"\n", "", 1)
}

func TestLintBalancedParenthesesStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `total = (a + 1) * 2
nested = mod(sin(0), 2)
message("(unbalanced in text")
x = 1 // trailing ( paren in comment
if (ready) then
until(n < 2)
endif
`)
	writeScript(t, dir, "skipped", `x = ("a//b" + 1
`)
	checkRun(t, dir, []string{"quiet", "skipped"}, "", "", 0)
}

func TestLintComparisonMixedWithUnparenthesizedAdditive(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "mixed.para", `if total + 1 > limit then
endif
if total > limit + 1 then
endif
until n - 1 < i
flag = a == b + 1
if (a + 1 < b) then
endif
if a < (b) + 1 then
endif
`)
	checkRun(t, dir, []string{"mixed.para"},
		warning("mixed.para", 1, comparisonGroupingMessage)+
			warning("mixed.para", 3, comparisonGroupingMessage)+
			warning("mixed.para", 5, comparisonGroupingMessage)+
			warning("mixed.para", 6, comparisonGroupingMessage)+
			warning("mixed.para", 7, comparisonGroupingMessage)+
			warning("mixed.para", 9, comparisonGroupingMessage), "", 0)
}

func TestLintGroupedComparisonsStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `if (a + 1) < (b - 2) then
endif
if ((a + 1) < b) then
endif
if a < -1 then
endif
if -a < b then
endif
total = a + 1
y = (a + 1) * 2 < b
message(mod(a + 1, b < 2))
message("a + 1 < b")
if a < b then
endif
if a < 1e-3 then
endif
`)
	checkRun(t, dir, []string{"quiet"}, "", "", 0)
}
