package main_test

import "testing"

const unbalancedParenthesesMessage = "A closing parenthesis or bracket is missing on this line. Add it where the expression ends."

const comparisonGroupingMessage = "The comparison and the unparenthesized + or - on this line share one group, so the grouping is ambiguous. Add parentheses around the operands."

func TestLintUnbalancedParentheses(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "parens.para", "total = (a + 1\r\nopen = sin(0\r\nclosed = sin(0)\nflag = a + 1 < (b\n")
	checkRun(t, dir, []string{"parens.para"},
		"parens.para:1: error: "+unbalancedParenthesesMessage+" [unbalanced-group]\n"+
			"parens.para:2: error: "+unbalancedParenthesesMessage+" [unbalanced-group]\n"+
			"parens.para:4: error: "+unbalancedParenthesesMessage+" [unbalanced-group]\n", "", 1)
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
	// The quoted ( never opens a group, so no unbalanced-group error; the
	// call balances only because the quoted ( is skipped, and counted with
	// it the call never closes, which is the quoted-open-parenthesis error.
	// The // inside the quoted string starts a comment, so the string never
	// closes and the line is skipped behind the string finding.
	checkRun(t, dir, []string{"quiet", "skipped"},
		"quiet:3: error: The quoted text \"(unbalanced in text\" holds a ( that the parentheses around it never close when quoted characters are counted, so the group gives no value. Put the text in a parameter on its own line, as in text = \"(unbalanced in text\", and use the parameter inside the parentheses. [quoted-open-parenthesis]\n"+
			"skipped:1: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n", "", 1)
}

func TestLintSurplusCloserStaysQuietByDefault(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "surplus.para", `total = count + 3)
mixed = 1 < 2) + 3
closed = (a + 1) + 3
`)
	// The default checks stay silent on a surplus closer; with -x the shape
	// is quirk 30's warning.
	checkRun(t, dir, []string{"surplus.para"}, "", "", 0)
	checkRun(t, dir, []string{"-x", "surplus.para"},
		warning("surplus.para", 1, "A closing parenthesis or bracket on this line closes nothing. Remove it or add the opening it matches.", "surplus-closer")+
			warning("surplus.para", 2, "A closing parenthesis or bracket on this line closes nothing. Remove it or add the opening it matches.", "surplus-closer"), "", 0)
}

func TestLintSkippedQuotingGetsOnlyTheStringFinding(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "skipped.para", `total = (count + "a//b//c" + 3
`)
	// The first // inside the quoted string starts a comment, so the line's
	// quoting never closes and only the string finding fires.
	checkRun(t, dir, []string{"skipped.para"},
		"skipped.para:1: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n", "", 1)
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
		warning("mixed.para", 1, comparisonGroupingMessage, "arithmetic-in-comparison")+
			"mixed.para:3: error: "+truthGroupingFor("+", ">")+" [operator-after-comparison]\n"+
			"mixed.para:5: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n"+
			warning("mixed.para", 5, comparisonGroupingMessage, "arithmetic-in-comparison")+
			"mixed.para:6: error: "+truthGroupingFor("+", "==")+" [operator-after-comparison]\n"+
			warning("mixed.para", 7, comparisonGroupingMessage, "arithmetic-in-comparison")+
			"mixed.para:9: error: "+truthGroupingFor("+", "<")+" [operator-after-comparison]\n", "", 1)
}

// truthGroupingFor spells the quirk 76 message for an operator that takes an
// unparenthesized comparison on its left.
func truthGroupingFor(outer, inner string) string {
	return "The " + outer + " on this line takes the unparenthesized " + inner + " on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own."
}

func TestLintGroupedComparisonsStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet", `if (a + 1) < (b - 2) then
endif
if ((a + 1) < b) then
endif
if a < (-1) then
endif
if -a < b then
endif
total = a + 1
y = (a + 1) * 2 < b
message(mod(a + 1, b < 2))
message("a + 1 < b")
if a < b then
endif
`)
	checkRun(t, dir, []string{"quiet"}, "", "", 0)
}
