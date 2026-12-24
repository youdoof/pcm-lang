package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"pcm-lang/internal/lint"
	"pcm-lang/internal/source"
)

const usageLine = "Usage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE..."

const usage = usageLine + `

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
`

// guideURL is the linter guide at the release tag this build reports, or
// at master for an unstamped dev build.
func guideURL() string {
	ref := version
	if ref == "dev" {
		ref = "master"
	}
	return "https://github.com/youdoof/pcm-lang/blob/" + ref + "/docs/lint.md"
}

// version is stamped at release time with -ldflags "-X main.version=<tag>";
// an unstamped build reports dev.
var version = "dev"

// stdinArgument is the file argument that stands for standard input, unless
// it follows "--": there it names a file.
const stdinArgument = "-"

// input is one script to check. Its path is the argument as given, which is
// also how the output names it.
type input struct {
	path  string
	stdin bool
}

var (
	errHelp    = errors.New("help requested")
	errVersion = errors.New("version requested")
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	inputs, lintOptions, err := fileArguments(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprintln(stdout, usage+guideURL())
			return 0
		}
		if errors.Is(err, errVersion) {
			fmt.Fprintf(stdout, "pcm-lint %s\n", version)
			return 0
		}
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usageLine)
		return 2
	}

	status := 0
	for _, in := range inputs {
		path := in.path
		script, _, err := in.read(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "%s: error: %s\n", path, err)
			status = 2
			continue
		}
		findings := lint.BareLineFeedFindings(script)
		analyzed, notes := lint.Analyze(script, lintOptions)
		findings = append(findings, analyzed...)
		// The input layer's findings come first, so on a shared line they
		// print before the line view's.
		sort.SliceStable(findings, func(i, j int) bool {
			return findings[i].Line < findings[j].Line
		})
		for _, finding := range findings {
			fmt.Fprintf(stdout, "%s:%d: %s: %s [%s]\n", path, finding.Line, finding.Kind, finding.Message, finding.Check)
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

func (in input) read(stdin io.Reader) (string, source.Encoding, error) {
	if in.stdin {
		return source.ReadStdin(stdin)
	}
	return source.ReadFile(in.path)
}

func fileArguments(args []string) ([]input, lint.Options, error) {
	var inputs []input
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
		if options && arg == "--version" {
			return nil, lint.Options{}, errVersion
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
		if options && arg == stdinArgument {
			inputs = append(inputs, input{path: arg, stdin: true})
			continue
		}
		if options && strings.HasPrefix(arg, "-") {
			return nil, lint.Options{}, fmt.Errorf("Unknown option %q.", arg)
		}
		inputs = append(inputs, input{path: arg})
	}
	if len(inputs) == 0 {
		return nil, lint.Options{}, fmt.Errorf("No input files supplied.")
	}
	return inputs, lintOptions, nil
}
