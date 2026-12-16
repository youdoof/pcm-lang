package main_test

import "testing"

func TestLintMalformedBlockHeaders(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "headers", "if total > 1 then total = 0\nendif\nif\nendif\nselectCase\nuntil\n")
	checkRun(t, dir, []string{"headers"},
		"headers:1: error: This if line has text after then. Move it to its own line inside the block. [malformed-block-header]\n"+
			"headers:3: error: The if statement is missing its condition. [malformed-block-header]\n"+
			"headers:5: error: The selectCase statement is missing its test expression. [malformed-block-header]\n"+
			"headers:6: error: The until statement is missing its condition. [malformed-block-header]\n"+
			"headers:6: error: This until closes the selectCase block opened at line 5. Close each block with its own closing keyword. [stray-closer]\n", "", 1)
}

func TestLintThenLessIfHeader(t *testing.T) {
	dir := t.TempDir()
	// A header without then is complete: its condition is the rest of the
	// line, and it pairs with endif like any if. A comment after then is
	// not text after then.
	writeScript(t, dir, "closed", "if total > 1\n    total = 0\nendif\nif (total == 0) // reset\n    total = 1\nendif\nif total == 1 then // done\nendif\n")
	writeScript(t, dir, "unclosed", "if total > 1\n    total = 0\n")
	checkRun(t, dir, []string{"closed", "unclosed"},
		"unclosed:1: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

func TestLintOneLineRepeat(t *testing.T) {
	dir := t.TempDir()
	// There is no one-line repeat: an until on the repeat line closes
	// nothing, so the loop is missing its until. A later until line
	// closes the loop instead. Either way the repeat line's tail is text
	// after repeat (quirk 49).
	writeScript(t, dir, "unclosed", "repeat pieces = 0 until pieces >= 3\nmessage(pieces)\n")
	writeScript(t, dir, "captured", "repeat pieces = 0 until pieces >= 3\npieces = 0\nuntil pieces == 0\n")
	checkRun(t, dir, []string{"unclosed", "captured"},
		"unclosed:1: error: Missing until for this repeat block. [unclosed-block]\n"+
			"unclosed:1: error: This repeat line has text after repeat. Move it to its own line inside the loop. [text-after-block-word]\n"+
			"captured:1: error: This repeat line has text after repeat. Move it to its own line inside the loop. [text-after-block-word]\n", "", 1)
}

func TestLintFormedBlockHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "formed", "if total > 1 then\nendif\nselectCase total\nendSelect\nrepeat\nuntil total > 1\n")
	checkRun(t, dir, []string{"formed"},
		// The headers are formed; the selection at line 3 has no case branch,
		// which is quirk 15's error.
		"formed:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]\n", "", 1)
}

func TestLintAmbiguousHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "ambiguous", "if \"oops\nIF ready\nuntil done\n")
	// The malformed-header check keeps its exact-case gate, and every
	// reader shares the parser's casing view (quirk 68): only a lower-case
	// if pairs, so the IF at line 2 opens no block and draws its own missing
	// endif, and the until at line 3 closes nothing.
	checkRun(t, dir, []string{"ambiguous"},
		"ambiguous:1: error: This string literal has no closing quote. [unterminated-string]\n"+
			"ambiguous:2: error: Missing endif for this IF block: an if pairs only when written in lower case, so no endif closes it. Write if, then, else and endif in lower case. [unclosed-block]\n"+
			"ambiguous:3: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]\n", "", 1)
}

func TestLintBareUntilReplacesSilentMissingUntil(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "bare-until", "repeat\nattempts = 0\nuntil\n")
	checkRun(t, dir, []string{"bare-until"},
		"bare-until:3: error: The until statement is missing its condition. [malformed-block-header]\n", "", 1)
}

func TestLintCaseElseWithoutCase(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "no-case", "selectCase batchSize\ncaseElse\n    tray = \"Other\"\nendSelect\n")
	checkRun(t, dir, []string{"no-case"},
		"no-case:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]\n"+
			"no-case:2: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse. [case-else-without-case]\n", "", 1)
}

func TestLintCaseElseWithCaseStaysQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "with-case", "selectCase batchSize\nCASE 1, 2\n    tray = \"Small\"\ncaseElse\n    tray = \"Other\"\nendSelect\n")
	checkRun(t, dir, []string{"with-case"}, "", "", 0)
}

func TestLintCaseElseCountsCasesAtItsOwnDepth(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "inner-case", "selectCase outer\n    case 1\n    selectCase inner\n        caseElse\n    endSelect\nendSelect\n")
	writeScript(t, dir, "outer-case", "selectCase outer\n    selectCase inner\n        case 1\n    endSelect\n    caseElse\nendSelect\n")
	checkRun(t, dir, []string{"inner-case", "outer-case"},
		"inner-case:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]\n"+
			"inner-case:4: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse. [case-else-without-case]\n"+
			"outer-case:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]\n"+
			"outer-case:2: error: This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch. [case-structure]\n"+
			"outer-case:5: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse. [case-else-without-case]\n", "", 1)
}

func TestLintCaseElseStaysQuietWhenSelectIsUncertain(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "uncertain", "selectCase a\n    caseElse\nendSelect extra\n")
	// The trailing text on the endSelect leaves the shipped caseElse check
	// silent, but the tree records the selection closing with no case, so
	// quirk 15 still reports it.
	checkRun(t, dir, []string{"uncertain"},
		"uncertain:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]\n", "", 1)
}
