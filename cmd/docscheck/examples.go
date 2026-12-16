package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// flagMarker overrides the flags of the heading section it sits in, for an
// example whose check runs behind a flag its top-level section does not imply.
const flagMarker = "<!-- docscheck-flags:"

// examplePair is one guide example: a text input block followed, with only
// whitespace between, by a text block of findings. Line is the input fence's
// line number.
type examplePair struct {
	Line    int
	Section string
	Flags   []string
	Input   string
	Output  string
}

// sectionFlags maps a top-level "##" heading to the flags its examples run
// with.
func sectionFlags(heading string) []string {
	switch {
	case strings.Contains(heading, "--extra-warnings"):
		return []string{"-x"}
	case strings.Contains(heading, "--external-params"):
		return []string{"-e"}
	case strings.Contains(heading, "--verbose"):
		return []string{"--verbose"}
	}
	return nil
}

type fence struct {
	line     int
	section  string
	flags    []string
	body     string
	isText   bool
	endIndex int // index of the closing fence line
}

// examplePairs returns every example pair in the guide, in document order.
// Only fences at column 0 count; CRLF line endings read like LF.
func examplePairs(doc string) []examplePair {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var pairs []examplePair
	var topFlags, flags []string
	section := ""
	var prev *fence
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "#"):
			if strings.HasPrefix(line, "## ") {
				topFlags = sectionFlags(line)
			}
			flags = topFlags
			section = line
			prev = nil
		case strings.HasPrefix(line, flagMarker):
			flags = strings.Fields(strings.TrimSuffix(strings.TrimPrefix(line, flagMarker), "-->"))
		case strings.HasPrefix(line, "```"):
			f := &fence{line: i + 1, section: section, flags: flags, isText: line == "```text"}
			var body []string
			for i++; i < len(lines) && lines[i] != "```"; i++ {
				body = append(body, lines[i]+"\n")
			}
			f.body = strings.Join(body, "")
			if prev != nil && prev.isText && f.isText &&
				!strings.HasPrefix(prev.body, "job:") && strings.HasPrefix(f.body, "job:") {
				pairs = append(pairs, examplePair{Line: prev.line, Section: prev.section, Flags: prev.flags, Input: prev.body, Output: f.body})
			}
			prev = f
		case strings.TrimSpace(line) != "":
			prev = nil
		}
	}
	return pairs
}

// checkExamples runs each pair's input with its flags and returns one failure
// per pair whose stdout differs from the guide's output block. The match is
// exact up to line endings.
func checkExamples(filename string, pairs []examplePair, run func(flags []string, input string) (string, error)) []string {
	var failures []string
	for _, pair := range pairs {
		got, err := run(pair.Flags, pair.Input)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s:%d: example in %q: %v", filename, pair.Line, pair.Section, err))
			continue
		}
		got = strings.ReplaceAll(got, "\r\n", "\n")
		if got != pair.Output {
			failures = append(failures, fmt.Sprintf("%s:%d: example in %q (flags %q) differs from the build\n--- guide ---\n%s--- build ---\n%s",
				filename, pair.Line, pair.Section, pair.Flags, pair.Output, got))
		}
	}
	return failures
}

// runExe returns a runner that writes the input to a file named job in a
// fresh directory and runs exe on it there, returning its stdout. A non-zero
// exit status is expected for examples that show errors.
func runExe(exe string) func(flags []string, input string) (string, error) {
	return func(flags []string, input string) (string, error) {
		dir, err := os.MkdirTemp("", "docscheck")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		if err := os.WriteFile(filepath.Join(dir, "job"), []byte(input), 0o644); err != nil {
			return "", err
		}
		cmd := exec.Command(exe, append(append([]string{}, flags...), "job")...)
		cmd.Dir = dir
		var stdout strings.Builder
		cmd.Stdout = &stdout
		if err := cmd.Run(); err != nil {
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() == 2 {
				return "", fmt.Errorf("running %s: %v", exe, err)
			}
		}
		return stdout.String(), nil
	}
}
