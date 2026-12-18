package main_test

import (
	"os"
	"path/filepath"
	"testing"
)

// writeRawScript writes source byte for byte, so a test can give it bare
// line feeds; writeScript ends its lines in CR LF.
func writeRawScript(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A bare line feed is not a line end in CALYPSO, so the input layer reports
// each merged run beside the findings of the editor's line view, ordered by
// line, the input finding first on a shared line.
func TestLintBareLineFeed(t *testing.T) {
	dir := t.TempDir()
	writeRawScript(t, dir, "lf-only", "if ready then\nnext\n")
	writeRawScript(t, dir, "crlf", "if ready then\r\nendif\r\n")
	checkRun(t, dir, []string{"lf-only", "crlf"},
		"lf-only:1: error: Missing endif for this if block. [unclosed-block]\n"+
			"lf-only:2: error: Lines 1 to 2 run as one statement: a line feed with no carriage return before it does not end a line. Save the file with CR LF line ends. [bare-line-feed]\n"+
			"lf-only:2: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]\n", "", 1)

	writeRawScript(t, dir, "clean-lf", "a = 1\nb = 2")
	checkRun(t, dir, []string{"clean-lf"},
		"clean-lf:2: error: Lines 1 to 2 run as one statement: a line feed with no carriage return before it does not end a line. Save the file with CR LF line ends. [bare-line-feed]\n", "", 1)
}
