package main_test

import "testing"

func TestLintForNextIndexCaseMismatch(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "case-mismatch.para", "// loop\r\nfor bin = 2 to 8\r\n\r\nNEXT Bin // closing index")
	checkRun(t, dir, []string{"case-mismatch.para"},
		"case-mismatch.para:4: error: Expected index bin after next to match this for block. [next-index-mismatch]\n", "", 1)
}

func TestLintForNextRecognizesUnderscoreAndCompactRange(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "ranges", "for _slot = 1 to 2\nnext _Slot\nfor slot = 1 to(2)\nnextother\n")
	checkRun(t, dir, []string{"ranges"},
		"ranges:2: error: Expected index _slot after next to match this for block. [next-index-mismatch]\n"+
			"ranges:4: error: Expected index slot after next to match this for block. [next-index-mismatch]\n", "", 1)
}

func TestLintBareNextCloserIsReported(t *testing.T) {
	// The bare next would close the inner loop at runtime; the linter
	// reports it once and degrades the pairing instead of reporting the
	// outer mismatch that no longer exists.
	dir := t.TempDir()
	writeScript(t, dir, "bare-next", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nfor row = 1 to 3\n  for bin = 2 to 8\n  NEXT // no comparable index\nnext other")
	checkRun(t, dir, []string{"bare-next"},
		"bare-next:4: error: A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next. [malformed-next]\n", "", 1)
}

func TestLintForNextReportsNonIdentifierCloserTails(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "unrecognizable", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nfor bin[slot] = 2 to 8\nnext other\nfor bin = 2 to 8\nnext \"Bin\"\nfor bin = 2 to 8\nnext 2bin\n")
	checkRun(t, dir, []string{"unrecognizable"},
		"unrecognizable:2: error: This for header does not start with an index name and =."+" Write the header as for index = start to end, with an optional step increment. [malformed-for-header]\n"+
			"unrecognizable:5: error: The text after next is not a single index name, so the index name is broken. Name the loop index after next. [malformed-next]\n"+
			"unrecognizable:7: error: The text after next is not a single index name, so the index name is broken. Name the loop index after next. [malformed-next]\n", "", 1)
}

func TestLintNextWithNoOpenForIsReported(t *testing.T) {
	// With no open for block, a bare next and a next with any tail close
	// nothing (quirk 10); a line-initial glued prefix and next = 1 are
	// ordinary assignments at top level.
	dir := t.TempDir()
	writeScript(t, dir, "top-level", "// lint-only fragment: pcm-lint fixture, not a runnable PCM script.\nnext\nnextstep=0\nnext i j\nnext = 1\n")
	checkRun(t, dir, []string{"top-level"},
		"top-level:2: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]\n"+
			"top-level:4: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]\n", "", 1)
}

func TestLintForNextMatchesNestedLoops(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "matching", "FOR row_2=1 TO 3\n  for bin = 2 to 8\n  next bin\nNeXt row_2\n")
	writeScript(t, dir, "inner-mismatch", "for row = 1 to 3\n  for bin = 2 to 8\n  next row\nnext row\n")
	checkRun(t, dir, []string{"matching"}, "", "", 0)
	checkRun(t, dir, []string{"inner-mismatch"},
		"inner-mismatch:3: error: Expected index bin after next to match this for block. [next-index-mismatch]\n", "", 1)
}

func TestLintForNextNeedsReliablePair(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "missing", "\nfor bin = 2 to 8\n// next other\n")
	writeScript(t, dir, "crossed", "if ready then\nfor bin = 2 to 8\nendif\nnext other\n")
	writeScript(t, dir, "malformed", "for row = 1 to 3\n  for bin = \"ab\" to 8\n  next other\nnext notRow\n")
	checkRun(t, dir, []string{"crossed", "malformed", "missing"},
		"crossed:3: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]\n"+
			"crossed:4: error: This next closes the if block opened at line 1. Close each block with its own closing keyword. [stray-closer]\n"+
			"malformed:3: error: Expected index bin after next to match this for block. [next-index-mismatch]\n"+
			"malformed:4: error: Expected index row after next to match this for block. [next-index-mismatch]\n"+
			"missing:2: error: Missing next for this for block. [unclosed-block]\n", "", 1)
}
