package main_test

import "testing"

func TestLintMalformedBlockHeaders(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "headers", "if total > 1\nif\nselectCase\nuntil\n")
	checkRun(t, dir, []string{"headers"},
		"headers:1: error: The if statement is missing its then.\n"+
			"headers:2: error: The if statement is missing its then.\n"+
			"headers:3: error: The selectCase statement is missing its test expression.\n"+
			"headers:4: error: The until statement is missing its condition.\n", "", 1)
}

func TestLintFormedBlockHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "formed", "if total > 1 then\nendif\nselectCase total\nendSelect\nrepeat\nuntil total > 1\n")
	checkRun(t, dir, []string{"formed"}, "", "", 0)
}

func TestLintAmbiguousHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "ambiguous", "if \"oops\nIF ready\nuntil = 5\n")
	checkRun(t, dir, []string{"ambiguous"},
		"ambiguous:1: error: This string literal has no closing quote.\n", "", 1)
}

func TestLintBareUntilReplacesSilentMissingUntil(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "bare-until", "repeat\nattempts = 0\nuntil\n")
	checkRun(t, dir, []string{"bare-until"},
		"bare-until:3: error: The until statement is missing its condition.\n", "", 1)
}

func TestLintCaseElseWithoutCase(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "no-case", "selectCase batchSize\ncaseElse\n    tray = \"Other\"\nendSelect\n")
	checkRun(t, dir, []string{"no-case"},
		"no-case:2: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.\n", "", 1)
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
		"inner-case:4: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.\n"+
			"outer-case:5: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.\n", "", 1)
}

func TestLintCaseElseStaysQuietWhenSelectIsUncertain(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "uncertain", "selectCase a\n    caseElse\nendSelect extra\n")
	checkRun(t, dir, []string{"uncertain"}, "", "", 0)
}
