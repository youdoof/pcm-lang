package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"pcm-lang/internal/lint"
)

const usageLine = "Usage: pcm-lint [--external-params] [--extra-warnings] [--help] [--] FILE..."

const usage = usageLine + `

pcm-lint checks PCM scripts without executing them and prints each finding as "path:line: kind: message".

  --external-params, -e
        Run the external-parameter advisory: check bare reads of external parameters — parameters the script reads but does not assign — which the default checks never report.
  --extra-warnings, -x
        Turn on the extra warning checks: checks that may fire on correct scripts, so they stay off by default.
  --help, -h
        Print this usage text and exit.
`

var errHelp = errors.New("help requested")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	paths, externalParams, _, err := fileArguments(args)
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
		findings, note := lint.Analyze(source, externalParams)
		for _, finding := range findings {
			fmt.Fprintf(stdout, "%s:%d: %s: %s\n", path, finding.Line, finding.Kind, finding.Message)
			if finding.Kind == lint.Error && status == 0 {
				status = 1
			}
		}
		if note != "" {
			fmt.Fprintf(stdout, "%s: note: %s\n", path, note)
		}
	}
	return status
}

func fileArguments(args []string) ([]string, bool, bool, error) {
	var paths []string
	externalParams := false
	extraWarnings := false
	options := true
	for _, arg := range args {
		if options && arg == "--" {
			options = false
			continue
		}
		if options && (arg == "--help" || arg == "-h") {
			return nil, false, false, errHelp
		}
		if options && (arg == "--external-params" || arg == "-e") {
			externalParams = true
			continue
		}
		if options && (arg == "--extra-warnings" || arg == "-x") {
			extraWarnings = true
			continue
		}
		if options && strings.HasPrefix(arg, "-") {
			return nil, false, false, fmt.Errorf("Unknown option %q.", arg)
		}
		paths = append(paths, arg)
	}
	if len(paths) == 0 {
		return nil, false, false, fmt.Errorf("No input files supplied.")
	}
	return paths, externalParams, extraWarnings, nil
}
