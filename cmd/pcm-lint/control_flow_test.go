package main_test

import "testing"

func TestLintMalformedBlockHeaders(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "headers", "if total > 1\nif\nselectCase\nuntil\n")
	checkRun(t, dir, []string{"headers"},
		"headers:1: error: The if statement is missing its then.\n"+
			"headers:2: error: The if statement is missing its then.\n"+
			"headers:3: error: The selectCase statement is missing its test expression.\n"+
			"headers:4: error: The until statement is missing its condition.\n"+
			"headers:4: error: This until closes the selectCase block opened at line 3. Close each block with its own closing keyword.\n", "", 1)
}

func TestLintFormedBlockHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "formed", "if total > 1 then\nendif\nselectCase total\nendSelect\nrepeat\nuntil total > 1\n")
	checkRun(t, dir, []string{"formed"},
		// The headers are formed; the selection at line 3 has no case branch,
		// which is quirk 15's error.
		"formed:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case.\n", "", 1)
}

func TestLintAmbiguousHeadersStayQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "ambiguous", "if \"oops\nIF ready\nuntil done\n")
	// The malformed-header check still keeps the exact-case gate the CLI
	// contract pinned, but the structural quirk findings judge the tree the
	// parser built: the case-folded IF at line 2 opens an if block, so the
	// until at line 3 closes the wrong kind of block. The until carries a
	// condition: an until followed by = with no repeat open is a name.
	checkRun(t, dir, []string{"ambiguous"},
		"ambiguous:1: error: This string literal has no closing quote.\n"+
			"ambiguous:3: error: This until closes the if block opened at line 2. Close each block with its own closing keyword.\n", "", 1)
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
		"no-case:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case.\n"+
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
		"inner-case:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case.\n"+
			"inner-case:4: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.\n"+
			"outer-case:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case.\n"+
			"outer-case:2: error: This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch.\n"+
			"outer-case:5: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.\n", "", 1)
}

func TestLintCaseElseStaysQuietWhenSelectIsUncertain(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "uncertain", "selectCase a\n    caseElse\nendSelect extra\n")
	// The trailing text on the endSelect leaves the shipped caseElse check
	// silent, but the tree records the selection closing with no case, so
	// quirk 15 still reports it.
	checkRun(t, dir, []string{"uncertain"},
		"uncertain:1: error: This selection has no case branch, so only its caseElse can run. Add at least one case.\n", "", 1)
}
