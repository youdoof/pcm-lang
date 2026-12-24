package main_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var executable string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pcm-lint-test-")
	if err != nil {
		panic(err)
	}
	code := runTests(m, dir)
	os.Exit(code)
}

func runTests(m *testing.M, dir string) int {
	defer os.RemoveAll(dir)
	executable = filepath.Join(dir, "pcm-lint")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	build := exec.Command("go", "build", "-o", executable, ".")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return 1
	}
	return m.Run()
}

func lint(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	return lintStdin(t, dir, "", args...)
}

// lintStdin runs pcm-lint with stdin, byte for byte, on standard input.
func lintStdin(t *testing.T, dir, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(executable, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("run pcm-lint: %v", err)
		}
		status = exit.ExitCode()
	}
	return stdout.String(), stderr.String(), status
}

func checkRun(t *testing.T, dir string, args []string, wantOut, wantErr string, wantStatus int) {
	t.Helper()
	checkStdinRun(t, dir, "", args, wantOut, wantErr, wantStatus)
}

// checkStdinRun is checkRun with stdin, byte for byte, on standard input.
func checkStdinRun(t *testing.T, dir, stdin string, args []string, wantOut, wantErr string, wantStatus int) {
	t.Helper()
	stdout, stderr, status := lintStdin(t, dir, stdin, args...)
	if stdout != wantOut || stderr != wantErr || status != wantStatus {
		t.Errorf("pcm-lint %q < %q\nstdout: %q (want %q)\nstderr: %q (want %q)\nstatus: %d (want %d)",
			args, stdin, stdout, wantOut, stderr, wantErr, status, wantStatus)
	}
}

func TestLintReferenceScripts(t *testing.T) {
	root := filepath.Join("..", "..")
	clean := filepath.Join("examples", "core-syntax.para")
	incomplete := filepath.Join("examples", "if-missing-endif.para")
	checkRun(t, root, []string{clean}, "", "", 0)
	checkRun(t, root, []string{incomplete}, incomplete+":2: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

// writeScript writes source with every line feed that has no carriage
// return before it turned into CR LF, the line end CALYPSO reads. A test
// that needs a bare line feed uses writeRawScript.
func writeScript(t *testing.T, dir, name, source string) string {
	t.Helper()
	var crlf strings.Builder
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' && (i == 0 || source[i-1] != '\r') {
			crlf.WriteByte('\r')
		}
		crlf.WriteByte(source[i])
	}
	return writeRawScript(t, dir, name, crlf.String())
}

func TestLintBlockTerminators(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "nested.para", "if ready then\nFOR bin=1 TO 2\nREPEAT\nSELECTCASE sample\ncase 1\nmessage(\"ready\")\nENDSELECT\nUNTIL ready\nNEXT bin\nendif\n")
	writeScript(t, dir, "open.txt", "// next bin\n\nif ready then\n  for bin = 1 to 2\n    repeat\n      selectCase sample\n        message(\"endSelect\")\n")
	writeScript(t, dir, "upper", "if ready then\nENDIF\n")
	writeScript(t, dir, "partial", "if ready then\nfor bin = 1 to 2\nnext bin")
	checkRun(t, dir, []string{"nested.para", "open.txt", "upper", "partial"},
		"open.txt:3: error: Missing endif for this if block. [unclosed-block]\n"+
			"open.txt:4: error: Missing next for this for block. [unclosed-block]\n"+
			"open.txt:5: error: Missing until for this repeat block. [unclosed-block]\n"+
			"open.txt:6: error: Missing endSelect for this selectCase block. [unclosed-block]\n"+
			"open.txt:7: error: This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch. [case-structure]\n"+
			"upper:1: error: Missing endif for this if block. [unclosed-block]\n"+
			"upper:2: warning: This ENDIF is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif. [miscased-if-word]\n"+
			"partial:1: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

func TestLintCompactBlockTerminators(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "compact", "for slot = 1 to 2\nNEXTslot\nrepeat\nuntil(1 < 2)\n")
	checkRun(t, dir, []string{"compact"}, "", "", 0)
}

func TestLintMissingEndifWithCompactThen(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "compact-if", "if (1 < 2)then\n    message(1)\n")
	checkRun(t, dir, []string{"compact-if"},
		"compact-if:1: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

func TestLintAmbiguousBoundaries(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "crossed", "if ready then\nfor bin = 1 to 2\nendif\nnext bin\n\nrepeat\n")
	writeScript(t, dir, "malformed", "if ready then\nif \"ab\" then\nendif\nfor bin = 1 to 2\nnext\n")
	writeScript(t, dir, "malformed-closer", "if ready then\nendif extra\n")
	writeScript(t, dir, "branches", "else\ncase 1\ncaseElse\nif ready then\nelse\nelse\nendif\n")
	writeScript(t, dir, "literals", "\"if ready then\"\nif \"a\"\" then for b\" == label then // opening\nmessage(\"a//b\")\n\"endif\"\n")

	checkRun(t, dir, []string{"crossed", "malformed", "malformed-closer", "branches", "literals"},
		"crossed:3: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]\n"+
			"crossed:4: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]\n"+
			"crossed:6: error: Missing until for this repeat block. [unclosed-block]\n"+
			"malformed:1: error: Missing endif for this if block. [unclosed-block]\n"+
			"malformed:2: error: This condition is a single literal, which cannot be a Boolean test. Compare it with a comparison operator, or use a Boolean expression. [non-boolean-condition]\n"+
			"malformed:5: error: A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next. [malformed-next]\n"+
			"malformed-closer:2: error: This endif line has text after endif. Move it to its own line after the block, or remove it. [text-after-block-word]\n"+
			"branches:1: error: This else has no open if. Remove it or add the if it belongs to. [stray-closer]\n"+
			"branches:2: error: This case has no open selectCase. Remove it or add the selectCase it belongs to. [stray-closer]\n"+
			"branches:3: error: This caseElse has no open selectCase. Remove it or add the selectCase it belongs to. [stray-closer]\n"+
			"branches:6: error: The if at line 4 already has an else. Remove the second else. [stray-closer]\n"+
			"literals:2: error: Missing endif for this if block. [unclosed-block]\n"+
			"literals:3: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n", "", 1)
}

func TestLintPathsAndEncodings(t *testing.T) {
	dir := t.TempDir()
	clean := writeScript(t, dir, "job café", "message(\"ready\")")
	writeScript(t, dir, "-setup", "message(\"ready\")")
	writeScript(t, dir, "-", "message(\"ready\")")
	checkRun(t, dir, []string{clean, "--", "-setup", "-"}, "", "", 0)

	// The UTF-8 encoding of Á contains a byte unmapped in Windows-1252.
	utf8Path := writeScript(t, dir, "z utf8", "\xef\xbb\xbf// Á\r\nif ready then\r\nrepeat")
	writeScript(t, dir, "a legacy.txt", "// caf\xe9 \x80\nif ready then\n")
	legacyPath := "." + string(filepath.Separator) + "a legacy.txt"
	checkRun(t, dir, []string{utf8Path, legacyPath},
		utf8Path+":2: error: Missing endif for this if block. [unclosed-block]\n"+
			utf8Path+":3: error: Missing until for this repeat block. [unclosed-block]\n"+
			legacyPath+":2: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

func TestLintUsageAndInputFailures(t *testing.T) {
	dir := t.TempDir()
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE..."
	checkRun(t, dir, nil, "", "No input files supplied.\n"+usageLineText+"\n", 2)
	checkRun(t, dir, []string{"--bad"}, "", "Unknown option \"--bad\".\n"+usageLineText+"\n", 2)
	writeScript(t, dir, "invalid.txt", "\x81")
	writeScript(t, dir, "later.txt", "if ready then\n")
	checkRun(t, dir, []string{"missing.txt", "invalid.txt", "later.txt"},
		"later.txt:1: error: Missing endif for this if block. [unclosed-block]\n",
		"missing.txt: error: Cannot read file: file not found.\n"+
			"invalid.txt: error: Cannot decode file: byte 0x81 is unmapped in Windows-1252.\n", 2)
	for _, arg := range []string{".", "later.*"} {
		stdout, stderr, status := lint(t, dir, arg, "later.txt")
		if stdout != "later.txt:1: error: Missing endif for this if block. [unclosed-block]\n" ||
			!strings.HasPrefix(stderr, arg+": error: Cannot read file:") || status != 2 {
			t.Errorf("pcm-lint %q: stdout %q, stderr %q, exit %d", arg, stdout, stderr, status)
		}
	}
}
