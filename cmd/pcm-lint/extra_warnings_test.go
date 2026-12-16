package main_test

import (
	"fmt"
	"testing"
)

const andOrGroupingMessage = "and and or share one group in this condition, so which way it groups is ambiguous. Add inner parentheses to make the grouping explicit."

func caseTwin(path string, line int, later, earlier string) string {
	return fmt.Sprintf("%s:%d: warning: %s defines a separate parameter from %s; PCM names are case-sensitive. [case-twin-name]\n", path, line, later, earlier)
}

func TestLintAndOrMixing(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "mixed.para", `flag = ready and low or high
if ready and low or high then
endif
until low or high and ready
flag = ready OR low AND high
`)
	// The until at line 4 closes no open block: the structural quirk
	// finding is an error, and it fires without -x as well.
	checkRun(t, dir, []string{"mixed.para"},
		"mixed.para:4: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n", "", 1)
	checkRun(t, dir, []string{"-x", "mixed.para"},
		warning("mixed.para", 1, andOrGroupingMessage, "mixed-and-or")+
			warning("mixed.para", 2, andOrGroupingMessage, "mixed-and-or")+
			"mixed.para:4: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n"+
			warning("mixed.para", 4, andOrGroupingMessage, "mixed-and-or")+
			warning("mixed.para", 5, andOrGroupingMessage, "mixed-and-or"), "", 1)
	checkRun(t, dir, []string{"--extra-warnings", "mixed.para"},
		warning("mixed.para", 1, andOrGroupingMessage, "mixed-and-or")+
			warning("mixed.para", 2, andOrGroupingMessage, "mixed-and-or")+
			"mixed.para:4: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n"+
			warning("mixed.para", 4, andOrGroupingMessage, "mixed-and-or")+
			warning("mixed.para", 5, andOrGroupingMessage, "mixed-and-or"), "", 1)
}

func TestLintAndOrGroupedStaysQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet.para", `flag = ready and low
flag = ready or low
flag = (ready and low) or high
flag = ready and (low or high)
flag = not (ready or low) and high
message(ready and low, low or high)
if (ready or low) and high then
endif
`)
	checkRun(t, dir, []string{"-x", "quiet.para"}, "", "", 0)
}

const powerGroupingMessage = "Chained ** shares one group on this line; the linter reads 2**3**2 as (2**3)**2. Add parentheses to make the grouping explicit."

func TestLintChainedPower(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "power.para", `power = 2**3**2
total = base ** exp1 ** exp2
if rate ** 2 ** 2 > limit then
endif
scaled = 2**3**(-2)
`)
	// A warning-only run still exits 0, and without -x the check is silent.
	checkRun(t, dir, []string{"power.para"}, "", "", 0)
	checkRun(t, dir, []string{"-x", "power.para"},
		warning("power.para", 1, powerGroupingMessage, "chained-power")+
			warning("power.para", 2, powerGroupingMessage, "chained-power")+
			warning("power.para", 3, powerGroupingMessage, "chained-power")+
			warning("power.para", 5, powerGroupingMessage, "chained-power"), "", 0)
}

func TestLintUngroupedPowersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet.para", `power = 2**3
power = (2**3)**2
power = 2**(3**2)
power = 2**3 * 4**2
total = mod(2**3, 3**2)
`)
	checkRun(t, dir, []string{"-x", "quiet.para"}, "", "", 0)
}

func TestLintCaseTwinNames(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "twins.para", `offset = 8
result = OFFSET + 1
TOTAL = 2
total = TOTAL + 1
x = X + 1
RESULT = 4
RESULT = 5
`)
	// A warning-only run still exits 0, and without -x the check is silent.
	checkRun(t, dir, []string{"twins.para"}, "", "", 0)
	checkRun(t, dir, []string{"-x", "twins.para"},
		caseTwin("twins.para", 2, "OFFSET", "offset")+
			caseTwin("twins.para", 4, "total", "TOTAL")+
			caseTwin("twins.para", 5, "X", "x")+
			caseTwin("twins.para", 6, "RESULT", "result"), "", 0)
}

func TestLintCaseTwinNearMisses(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quiet.para", `total = 1
total = total + 1
flag = true and false
message(True, FALSE, PI)
sin(2)
SIN = 3
for Index = 1 to 10
next Index
goto ready
ready:
READY = 1
`)
	checkRun(t, dir, []string{"-x", "quiet.para"}, "", "", 0)
}

// Quirk 25 after the closing-word correction (Linter-only): a closing or
// branch word followed by = is a name when no block of its own kind is
// open, so the default run stays silent and -x names the block in which
// the line would read as the keyword. then is no keyword at the head of a
// line, so it stays silent in both modes. Inside its own block the word
// keeps its keyword reading, and -x says so.
func TestLintClosingWordsAsNames(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "top.para", "until = 3\ncase = 1\ncaseElse = 1\nelse = 1\nendif = 1\nthen = 1\nendSelect = 1\n")
	writeScript(t, dir, "inblock.para", "repeat\n    tries = 1\nuntil = 3\nselectCase k\ncase = 1\n    tray = 2\nendSelect\nif ready then\n    tray = 1\nelse = 1\n    tray = 2\nendif\n")
	name := func(line int, word, block string) string {
		return warning("top.para", line, "The name "+word+" is spelled like the keyword "+word+"; inside an open "+block+
			" block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", "keyword-as-name")
	}
	statement := func(line int, word string) string {
		return warning("inblock.para", line, "This line is read as the "+word+" statement, not an assignment to a name. Use a name that is not spelled like a keyword.", "keyword-as-name")
	}
	// Inside an open if, else = 1 is the else branch word with text after
	// it (quirk 49); inside an open selectCase, case = 1 is a case whose
	// match starts with a comparison operator and has no is (quirk 50).
	// until = 3 inside its repeat closes the loop with a condition that is
	// not one expression: quirk 67 reports it by default (ticket 65).
	untilCloser := "inblock.para:3: error: The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until. [malformed-condition]\n"
	caseMissingIs := "inblock.para:5: error: This case match = 1 starts with a comparison operator but has no is, so it is not written as a comparison. Write it as is == 1. [case-comparison-without-is]\n"
	elseTail := "inblock.para:10: error: This else line has text after else. Move it to its own line inside the else branch. [text-after-block-word]\n"
	checkRun(t, dir, []string{"top.para", "inblock.para"}, untilCloser+caseMissingIs+elseTail, "", 1)
	checkRun(t, dir, []string{"-x", "top.para", "inblock.para"},
		name(1, "until", "repeat")+
			name(2, "case", "selectCase")+
			name(3, "caseElse", "selectCase")+
			name(4, "else", "if")+
			name(5, "endif", "if")+
			name(7, "endSelect", "selectCase")+
			untilCloser+
			statement(3, "until")+
			caseMissingIs+
			statement(5, "case")+
			elseTail+
			statement(10, "else"), "", 1)
}
