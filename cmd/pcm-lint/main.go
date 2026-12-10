package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"pcm-lang/internal/lint"
)

const usageLine = "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--] FILE..."

const usage = usageLine + `

pcm-lint checks PCM scripts without executing them and prints each finding as "path:line: kind: message". Only error findings give exit status 1; warnings, advisories, and notes never do.

Options:
  --external-params, -e
        Run the external-parameter advisory: report bare reads of external parameters — parameters the script reads but does not assign — which the default checks never report. One note names each statement the advisory could not check; a goto anywhere in the script skips the advisory for the whole file.
  --extra-warnings, -x
        Turn on the extra warning checks: checks that may fire on correct scripts, so they stay off by default.
  --verbose, -v
        Print coverage notes after each file's findings: the content lines read and skipped for unclosed quoting, blocks paired by kind and dropped as uncertain, and, when nothing in a non-empty file was recognized, a note saying so. The notes never change a finding, its order, or the exit status.
  --help, -h
        Print this usage text and exit.
  --
        End the options, so a file name after it may start with a dash.

Default checks (always on):
  missing block terminator (error) — a recognized block never reaches its closing keyword.
  for/next index mismatch (error) — the name after next differs from the index in the for header.
  malformed next closer (error) — a for block closes with a bare next, so the loop variable is lost and the run aborts, or with a tail after next that is not a single index name, so the index name is broken and the body truncates.
  malformed block header (error) — an if without then, a selectCase without a test expression, or a bare until; other malformed-looking headers stay silent.
  caseElse without case (error) — only the default branch can run, because no case precedes caseElse.
  digit-leading assignment target (error) — the assignment target, plain or before its brackets, starts with a digit, which is not a valid parameter name.
  two-name assignment target (error) — two names stand where one assignment target belongs, so nothing is assigned.
  invalid assignment target (error) — the assignment target starts with a digit and carries more names, so nothing is assigned; use a single parameter name as the target.
  unterminated string literal (error) — the line's quotes do not close; the line gets this check alone, because its tokens cannot be recognized reliably.
  string literal as index (error) — the brackets of an indexed access hold quoted text instead of a number.
  single = in a condition (error) — the condition compares with a single =; PCM requires == for equality, so the line cannot compare as written.
  unbalanced parentheses (error) — the line leaves a "(" unclosed; add the missing closing parenthesis where the expression ends.
  step 0 (warning) — the for header carries the literal step value 0, which adds nothing to the index and can repeat indefinitely.
  loop index reassigned (warning) — the body assigns the loop index, which PCM reads back before adding the step.
  quoted Boolean (warning) — the assigned value is quoted text, so the parameter holds the text "true" or "false" instead of the unquoted Boolean.
  comparison with unparenthesized + or - (warning) — a comparison and a binary + or - share one parenthesis group, which PCM groups at one left-to-right level.

Extra checks, on with --extra-warnings:
  case-twin names (warning) — a name differs only in case from an earlier one, so the two spellings define separate parameters.
  and/or mixing (warning) — and and or share one parenthesis group, which PCM groups from left to right.
  chained ** (warning) — two ** operators share one parenthesis group, which PCM evaluates from left to right.

The repository's linter guide (docs/lint.md) describes every check with examples.
`

var errHelp = errors.New("help requested")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	paths, lintOptions, err := fileArguments(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usageLine)
		return 2
	}

	status := 0
	for _, path := range paths {
		source, err := readSource(path)
		if err != nil {
			fmt.Fprintf(stderr, "%s: error: %s\n", path, err)
			status = 2
			continue
		}
		findings, notes := lint.Analyze(source, lintOptions)
		for _, finding := range findings {
			fmt.Fprintf(stdout, "%s:%d: %s: %s\n", path, finding.Line, finding.Kind, finding.Message)
			if finding.Kind == lint.Error && status == 0 {
				status = 1
			}
		}
		for _, note := range notes {
			fmt.Fprintf(stdout, "%s: note: %s\n", path, note)
		}
	}
	return status
}

func fileArguments(args []string) ([]string, lint.Options, error) {
	var paths []string
	var lintOptions lint.Options
	options := true
	for _, arg := range args {
		if options && arg == "--" {
			options = false
			continue
		}
		if options && (arg == "--help" || arg == "-h") {
			return nil, lint.Options{}, errHelp
		}
		if options && (arg == "--external-params" || arg == "-e") {
			lintOptions.ExternalParams = true
			continue
		}
		if options && (arg == "--extra-warnings" || arg == "-x") {
			lintOptions.ExtraWarnings = true
			continue
		}
		if options && (arg == "--verbose" || arg == "-v") {
			lintOptions.Verbose = true
			continue
		}
		if options && strings.HasPrefix(arg, "-") {
			return nil, lint.Options{}, fmt.Errorf("Unknown option %q.", arg)
		}
		paths = append(paths, arg)
	}
	if len(paths) == 0 {
		return nil, lint.Options{}, fmt.Errorf("No input files supplied.")
	}
	return paths, lintOptions, nil
}
