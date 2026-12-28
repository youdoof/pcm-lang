package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// flagMarker overrides the flags of the heading section it sits in, for an
// example whose check runs behind a flag its top-level section does not imply.
const flagMarker = "<!-- docscheck-flags:"

// lineFeedMarker keeps the bare line feeds of the examples in the heading
// section it sits in. Every other example's input runs with CR LF line
// ends, the only line end CALYPSO reads.
const lineFeedMarker = "<!-- docscheck-line-ends: lf -->"

// blockSource says where a fenced block stands in a guide and how a script in
// it runs. Line is the opening fence's line number. Flags and BareLineFeeds are
// what the block's section and markers set; BareLineFeeds runs the script as
// written, with LF line ends.
type blockSource struct {
	Line          int
	Section       string
	Flags         []string
	BareLineFeeds bool
}

// examplePair is one guide example: a pcm input block followed, with only
// whitespace between, by a text block of findings. Its source is the input
// block's.
type examplePair struct {
	blockSource
	Input  string
	Output string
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

// codeBlock is one fenced block at column 0 of a guide. Text is the block's
// body with LF line ends.
type codeBlock struct {
	blockSource
	Tag      string // the word after the opening fence
	Adjacent bool   // only blank lines stand between it and the block before
	Text     string
}

// codeBlocks returns every block of the guide, in document order. CRLF line
// endings read like LF.
func codeBlocks(doc string) []codeBlock {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var blocks []codeBlock
	var topFlags, flags []string
	bareLineFeeds, adjacent := false, false
	section := ""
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
			adjacent = false
		case line == lineFeedMarker:
			bareLineFeeds = true
		case strings.HasPrefix(line, flagMarker):
			flags = strings.Fields(strings.TrimSuffix(strings.TrimPrefix(line, flagMarker), "-->"))
		case strings.HasPrefix(line, "```"):
			block := codeBlock{
				blockSource: blockSource{Line: i + 1, Section: section, Flags: flags, BareLineFeeds: bareLineFeeds},
				Tag:         strings.TrimPrefix(line, "```"),
				Adjacent:    adjacent,
			}
			for i++; i < len(lines) && lines[i] != "```"; i++ {
				block.Text += lines[i] + "\n"
			}
			blocks = append(blocks, block)
			adjacent = true
		case strings.TrimSpace(line) != "":
			adjacent = false
		}
	}
	return blocks
}

// examplePairs returns every example pair in the guide, in document order. A
// text block right after an input block that mixes job: lines with other lines
// is a problem, not a silent non-pair: it would otherwise drop out of the
// check.
func examplePairs(doc string) ([]examplePair, []blockProblem) {
	var pairs []examplePair
	var problems []blockProblem
	var input *examplePair // the script block just before, if it can be an input
	for _, block := range codeBlocks(doc) {
		if !block.Adjacent {
			input = nil
		}
		isOutput := input != nil && block.Tag == "text"
		all, some := findingLines(block.Text)
		switch {
		case isOutput && all:
			input.Output = block.Text
			pairs = append(pairs, *input)
		case isOutput && some:
			problems = append(problems, blockProblem{block.Line, "output block mixes job: finding lines with other lines"})
		}
		input = nil
		if block.Tag == "pcm" && !all && !some {
			input = &examplePair{blockSource: block.blockSource, Input: block.Text}
		}
	}
	return pairs, problems
}

var (
	// guideFenceRe matches the opening line of a fenced block, in a list too.
	guideFenceRe = regexp.MustCompile("^\\s*```([a-z]*)$")
	// outputLineRe matches a line that pcm-lint prints on any file.
	outputLineRe = regexp.MustCompile(`^\S+:(?:\d+:)? (?:error|warning|advisory|note): `)
)

// tagProblems returns a problem for each fenced block of the linter guide,
// indented ones included, whose tag does not say what it holds: pcm for a
// script, text for the linter's output, sh for a command. A block of text that
// is neither carries a docscheck-not-a-script marker (see published.go).
func tagProblems(doc string) []blockProblem {
	var problems []blockProblem
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	marked := false // only blank lines stand between a marker and this line
	for i := 0; i < len(lines); i++ {
		fence := guideFenceRe.FindStringSubmatch(lines[i])
		if fence == nil {
			if strings.TrimSpace(lines[i]) != "" {
				marked = notAScriptRe.MatchString(strings.TrimSpace(lines[i]))
			}
			continue
		}
		at, isOutput := i+1, false
		for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
			isOutput = isOutput || outputLineRe.MatchString(strings.TrimSpace(lines[i]))
		}
		switch tag := fence[1]; {
		case tag != "pcm" && tag != "text" && tag != "sh":
			problems = append(problems, blockProblem{at, "a code block that is not ```pcm, ```text or ```sh"})
		case tag == "pcm" && isOutput:
			problems = append(problems, blockProblem{at, "output tagged ```pcm: tag it ```text"})
		case tag == "text" && !isOutput && !marked:
			problems = append(problems, blockProblem{at, "a script tagged ```text: tag it ```pcm, or mark the block docscheck-not-a-script with the reason"})
		}
		marked = false
	}
	return problems
}

// checkExamples runs each pair's input with its flags and returns one failure
// per pair whose stdout differs from the guide's output block. The match is
// exact up to line endings. Each input runs with CR LF line ends unless the
// pair keeps its bare line feeds.
func checkExamples(filename string, pairs []examplePair, run func(flags []string, input string) (string, error)) []string {
	var failures []string
	for _, pair := range pairs {
		got, err := run(pair.Flags, withLineEnds(pair.Input, pair.BareLineFeeds))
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

// withLineEnds returns a block's text as a file holds it: with CR LF line
// ends, or as written when the example keeps its bare line feeds.
func withLineEnds(text string, bareLineFeeds bool) string {
	if bareLineFeeds {
		return text
	}
	return strings.ReplaceAll(text, "\n", "\r\n")
}

// exitUsage is the exit status of both tools for a usage or input failure
// (README for pcm-lint: "Usage and input failures go to stderr and give exit
// status 2"; the exit status table in docs/fmt.md for pcm-fmt). Status 1 from
// pcm-lint only means an error finding, which examples that show errors expect.
const exitUsage = 2

// runLint returns a runner that gives the stdout of the pcm-lint binary exe on
// an input.
func runLint(exe string) func(flags []string, input string) (string, error) {
	return func(flags []string, input string) (string, error) {
		stdout, _, err := runTool(exe, flags, input)
		return stdout, err
	}
}

// runFormat returns a runner that gives the stdout and stderr of the pcm-fmt
// binary exe on an input.
func runFormat(exe string) func(flags []string, input string) (string, string, error) {
	return func(flags []string, input string) (string, string, error) {
		return runTool(exe, flags, input)
	}
}

// runTool writes the input to a file named job in a fresh directory and runs
// exe on it there. An exit status of 1 is not a failure.
func runTool(exe string, flags []string, input string) (stdout, stderr string, err error) {
	dir, err := os.MkdirTemp("", "docscheck")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "job"), []byte(input), 0o644); err != nil {
		return "", "", err
	}
	cmd := exec.Command(exe, append(append([]string{}, flags...), "job")...)
	cmd.Dir = dir
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() == exitUsage {
			return "", "", fmt.Errorf("running %s: %v\n%s", exe, err, errOut.String())
		}
	}
	return out.String(), errOut.String(), nil
}
