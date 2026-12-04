package main_test

import "testing"

const unbalancedParenthesesMessage = "The parentheses on this line do not balance, so the expression is not evaluated. Close the parentheses."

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
