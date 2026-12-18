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

// lineFeedMarker keeps the bare line feeds of the examples in the heading
// section it sits in. Every other example's input runs with CR LF line
// ends, the only line end CALYPSO reads.
const lineFeedMarker = "<!-- docscheck-line-ends: lf -->"

// examplePair is one guide example: a text input block followed, with only
// whitespace between, by a text block of findings. Line is the input fence's
// line number. BareLineFeeds runs Input as written, with LF line ends.
type examplePair struct {
	Line          int
	Section       string
	Flags         []string
	BareLineFeeds bool
	Input         string
	Output        string
}

// topLevelFlags maps a top-level "##" section name to the flags its examples
// run with. This is the one home of the mapping; the maintainer note atop
// docs/lint.md points here.
var topLevelFlags = map[string][]string{
	"Extra warnings":                  {"-x"},
	"The external-parameter advisory": {"-e"},
	"Coverage notes":                  {"--verbose"},
}

// sectionFlags returns the flags for a "##" heading line: its name, with any
// trailing parenthetical such as "(`--verbose`)" dropped, looked up in
// topLevelFlags. A heading that merely mentions a flag maps to none.
func sectionFlags(heading string) []string {
	name := strings.TrimPrefix(heading, "## ")
	if paren := trailingRe.FindStringIndex(name); paren != nil {
		name = name[:paren[0]]
	}
	return topLevelFlags[strings.TrimSpace(name)]
}

// blockProblem is a guide block that looks like an example's output but
// cannot be checked. Line is the block's fence line.
type blockProblem struct {
	Line int
	Msg  string
}

// findingLines reports whether a block's non-empty lines start with "job:":
// all of them (and at least one), or only some.
func findingLines(body string) (all, some bool) {
	lines, findings := 0, 0
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines++
		if strings.HasPrefix(line, "job:") {
			findings++
		}
	}
	return findings > 0 && findings == lines, findings > 0 && findings < lines
}

// examplePairs returns every example pair in the guide, in document order.
// Only fences at column 0 count; CRLF line endings read like LF. A text block
// right after an input block that mixes job: lines with other lines is a
// problem, not a silent non-pair: it would otherwise drop out of the check.
func examplePairs(doc string) ([]examplePair, []blockProblem) {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var pairs []examplePair
	var problems []blockProblem
	var topFlags, flags []string
	bareLineFeeds := false
	section := ""
	var input *examplePair // the text block just before, if it can be an input
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "#"):
			if strings.HasPrefix(line, "## ") {
				topFlags = sectionFlags(line)
			}
			flags = topFlags
			bareLineFeeds = false
			section = line
			input = nil
		case line == lineFeedMarker:
			bareLineFeeds = true
		case strings.HasPrefix(line, flagMarker):
			flags = strings.Fields(strings.TrimSuffix(strings.TrimPrefix(line, flagMarker), "-->"))
		case strings.HasPrefix(line, "```"):
			fenceLine, isText := i+1, line == "```text"
			var body []string
			for i++; i < len(lines) && lines[i] != "```"; i++ {
				body = append(body, lines[i]+"\n")
			}
			text := strings.Join(body, "")
			all, some := findingLines(text)
			switch {
			case input != nil && isText && all:
				input.Output = text
				pairs = append(pairs, *input)
			case input != nil && isText && some:
				problems = append(problems, blockProblem{fenceLine, "output block mixes job: finding lines with other lines"})
			}
			input = nil
			if isText && !all && !some {
				input = &examplePair{Line: fenceLine, Section: section, Flags: flags, BareLineFeeds: bareLineFeeds, Input: text}
			}
		case strings.TrimSpace(line) != "":
			input = nil
		}
	}
	return pairs, problems
}

// checkExamples runs each pair's input with its flags and returns one failure
// per pair whose stdout differs from the guide's output block. The match is
// exact up to line endings. Each input runs with CR LF line ends unless the
// pair keeps its bare line feeds.
func checkExamples(filename string, pairs []examplePair, run func(flags []string, input string) (string, error)) []string {
	var failures []string
	for _, pair := range pairs {
		input := pair.Input
		if !pair.BareLineFeeds {
			input = strings.ReplaceAll(input, "\n", "\r\n")
		}
		got, err := run(pair.Flags, input)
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

// exitUsage is pcm-lint's exit status for a usage or input failure (README:
// "Usage and input failures go to stderr and give exit status 2"). Status 1
// only means an error finding, which examples that show errors expect.
const exitUsage = 2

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
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() == exitUsage {
				return "", fmt.Errorf("running %s: %v", exe, err)
			}
		}
		return stdout.String(), nil
	}
}
