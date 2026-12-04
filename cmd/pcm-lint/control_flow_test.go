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
	checkRun(t, dir, []string{"ambiguous"}, "", "", 0)
}

func TestLintBareUntilReplacesSilentMissingUntil(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "bare-until", "repeat\nattempts = 0\nuntil\n")
	checkRun(t, dir, []string{"bare-until"},
		"bare-until:3: error: The until statement is missing its condition.\n", "", 1)
}
