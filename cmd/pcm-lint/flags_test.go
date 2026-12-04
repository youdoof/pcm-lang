package main_test

import "testing"

const usageHeaderText = `Usage: pcm-lint [--external-params] [--extra-warnings] [--help] [--] FILE...

pcm-lint checks PCM scripts without executing them and prints each finding as "path:line: kind: message".

  --external-params, -e
        Run the external-parameter advisory: check bare reads of external parameters — parameters the script reads but does not assign — which the default checks never report.
  --extra-warnings, -x
        Turn on the extra warning checks: checks that may fire on correct scripts, so they stay off by default.
  --help, -h
        Print this usage text and exit.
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
	usageLineText := "Usage: pcm-lint [--external-params] [--extra-warnings] [--help] [--] FILE...\n"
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
