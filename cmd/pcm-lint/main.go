package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"pcm-lang/internal/lint"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	paths, externalParams, err := fileArguments(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, "Usage: pcm-lint [--external-params] [--] FILE...")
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

func fileArguments(args []string) ([]string, bool, error) {
	var paths []string
	externalParams := false
	options := true
	for _, arg := range args {
		if options && arg == "--" {
			options = false
			continue
		}
		if options && arg == "--external-params" {
			externalParams = true
			continue
		}
		if options && strings.HasPrefix(arg, "-") {
			return nil, false, fmt.Errorf("Unknown option %q.", arg)
		}
		paths = append(paths, arg)
	}
	if len(paths) == 0 {
		return nil, false, fmt.Errorf("No input files supplied.")
	}
	return paths, externalParams, nil
}
