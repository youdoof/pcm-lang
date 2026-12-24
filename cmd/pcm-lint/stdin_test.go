package main_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checkStdinRun is checkRun with stdin, byte for byte, on standard input.
func checkStdinRun(t *testing.T, dir, stdin string, args []string, wantOut, wantErr string, wantStatus int) {
	t.Helper()
	stdout, stderr, status := lintStdin(t, dir, stdin, args...)
	if stdout != wantOut || stderr != wantErr || status != wantStatus {
		t.Errorf("pcm-lint %q < %q\nstdout: %q (want %q)\nstderr: %q (want %q)\nstatus: %d (want %d)",
			args, stdin, stdout, wantOut, stderr, wantErr, status, wantStatus)
	}
}

func TestLintStandardInputDecoding(t *testing.T) {
	dir := t.TempDir()
	const missingEndif = "-:2: error: Missing endif for this if block. [unclosed-block]\n"
	checkStdinRun(t, dir, "\xef\xbb\xbf// Á\r\nif ready then\r\n", []string{"-"}, missingEndif, "", 1)
	checkStdinRun(t, dir, "// caf\xe9 \x80\r\nif ready then\r\n", []string{"-"}, missingEndif, "", 1)

	// An input failure names standard input as -, and the run goes on.
	writeScript(t, dir, "later.txt", "if ready then\n")
	checkStdinRun(t, dir, "\x81", []string{"-", "later.txt"},
		"later.txt:1: error: Missing endif for this if block. [unclosed-block]\n",
		"-: error: Cannot decode file: byte 0x81 is unmapped in Windows-1252.\n", 2)
}

// The help text, the README and the guide's Compatibility section each say
// what - means, in the same words.
func TestStandardInputIsDescribedAlike(t *testing.T) {
	const want = "A FILE of - reads standard input. For a file named -, write ./-."
	help, _, _ := lint(t, t.TempDir(), "--help")
	readme := readDoc(t, "README.md")
	_, compatibility, _ := strings.Cut(readDoc(t, "docs", "lint.md"), "\n## Compatibility\n")
	compatibility, _, _ = strings.Cut(compatibility, "\n## ")
	for name, text := range map[string]string{
		"--help":                      help,
		"README.md":                   readme,
		"docs/lint.md, Compatibility": compatibility,
	} {
		plain := strings.Join(strings.Fields(strings.ReplaceAll(text, "`", "")), " ")
		if !strings.Contains(plain, want) {
			t.Errorf("%s does not say %q", name, want)
		}
	}
}

func readDoc(t *testing.T, path ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
