package main_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const usageHeaderText = `Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...

pcm-lint checks PCM scripts for ZEISS CALYPSO 2021 without running them, and prints each finding as "path:line: kind: message [check-name]".

A FILE of - reads standard input. For a file named -, write ./-.

Options:
  --external-params, -e
        Also run the external-parameter advisory: reads of parameters the script never assigns.
  --extra-warnings, -x
        Also run the extra warning checks, which may fire on correct scripts.
  --verbose, -v
        Print coverage notes after each file's findings. Notes never change a finding or the exit status.
  --help, -h
        Print this help and exit.
  --version
        Print the version and exit.
  --
        End the options, so a file name after it may start with a dash.

Exit status: 0 if no error was found, 1 if any error finding was printed, 2 on a usage or input failure (2 wins).

The linter guide explains every check, by its check name:
https://github.com/youdoof/pcm-lang/blob/master/docs/lint.md
`

func TestLintExtraWarningsFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "job", "message(sampleCount)\n")
	// -x is accepted, leaves the default checks unchanged, and does not
	// enable the external-parameter advisory.
	checkRun(t, dir, []string{"-x", "job"}, "", "", 0)
	checkRun(t, dir, []string{"--extra-warnings", "job"}, "", "", 0)
	// -x combines with the external-params flag.
	checkRun(t, dir, []string{"-x", "--external-params", "job"}, advisory("job", 1, "sampleCount"), "", 0)
}

func TestLintHelpAfterEndOfOptions(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "-h", "message(\"ready\")")
	checkRun(t, dir, []string{"--", "-h"}, "", "", 0)
}

func TestLintShortOptionRejections(t *testing.T) {
	dir := t.TempDir()
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...\n"
	// Short forms are plain aliases: combined forms are not supported.
	checkRun(t, dir, []string{"-ex"}, "", "Unknown option \"-ex\".\n"+usageLineText, 2)
	// An unknown option reports usage on stderr even when -h follows it.
	checkRun(t, dir, []string{"--bad", "-h"}, "", "Unknown option \"--bad\".\n"+usageLineText, 2)
}

func TestLintHelpFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "later.txt", "if ready then\n")
	checkRun(t, dir, []string{"--help"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h", "later.txt"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"-h", "--bad"}, usageHeaderText, "", 0)
}

func TestLintVersionFlag(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "later.txt", "if ready then\n")
	// An unstamped build reports dev.
	checkRun(t, dir, []string{"--version"}, "pcm-lint dev\n", "", 0)
	// Like --help, it ends the run before any file is read.
	checkRun(t, dir, []string{"--version", "later.txt"}, "pcm-lint dev\n", "", 0)
	checkRun(t, dir, []string{"-x", "--version", "--bad"}, "pcm-lint dev\n", "", 0)
	// The first of --help and --version wins.
	checkRun(t, dir, []string{"--help", "--version"}, usageHeaderText, "", 0)
	checkRun(t, dir, []string{"--version", "--help"}, "pcm-lint dev\n", "", 0)
	// It has no short form, and after -- it is a file name.
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...\n"
	checkRun(t, dir, []string{"-V"}, "", "Unknown option \"-V\".\n"+usageLineText, 2)
	checkRun(t, dir, []string{"--", "--version"}, "", "--version: error: Cannot read file: file not found.\n", 2)
}

func TestLintVersionStamped(t *testing.T) {
	stamped := filepath.Join(t.TempDir(), "pcm-lint-stamped")
	if runtime.GOOS == "windows" {
		stamped += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X main.version=v9.8.7", "-o", stamped, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("stamped build: %v\n%s", err, out)
	}
	out, err := exec.Command(stamped, "--version").Output()
	if err != nil {
		t.Fatalf("run stamped build: %v", err)
	}
	if got, want := string(out), "pcm-lint v9.8.7\n"; got != want {
		t.Errorf("stamped --version = %q, want %q", got, want)
	}
	// The guide URL in --help points at the stamped tag, not master.
	help, err := exec.Command(stamped, "--help").Output()
	if err != nil {
		t.Fatalf("run stamped build --help: %v", err)
	}
	wantURL := "https://github.com/youdoof/pcm-lang/blob/v9.8.7/docs/lint.md\n"
	if !strings.HasSuffix(string(help), wantURL) {
		t.Errorf("stamped --help ends %q, want it to end with %q", lastLine(string(help)), wantURL)
	}
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	return lines[len(lines)-1]
}
