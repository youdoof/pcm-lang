package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The markers of the published examples, HTML comments that no reader of the
// page sees. Each stands on a line of its own at column 0.
//
//	<!- - docscheck-expect: 2: error [unclosed-block] - ->
//	<!- - docscheck-expect NAME.para: 2: error [unclosed-block] - ->
//	<!- - docscheck-not-a-script: a syntax template - ->
//	<!- - docscheck-output: size-check.txt - ->
//
// (without the spaces inside the dashes). The first names a finding that the
// code block right below must draw: the line in the script, the kind and the
// check name. A block with several findings carries one marker for each. The
// second does the same for a script file in the page's directory, and may
// stand anywhere in the page. The third, with its reason, takes the block
// right below out of the check: output, a template, or a command. The linter
// guide uses the third too, for text that is neither a script nor output. The
// fourth stands above a text block that shows what pcm-lint prints, without any
// flag, for the script block before it, saved in a file with the name given.
var (
	expectRe     = regexp.MustCompile(`^<!-- docscheck-expect(?: ([^\s:]+\.para))?: (\d+): (error|warning|advisory) \[([a-z-]+)\] -->$`)
	notAScriptRe = regexp.MustCompile(`^<!-- docscheck-not-a-script: \S.* -->$`)
	outputRe     = regexp.MustCompile(`^<!-- docscheck-output: (\S.*) -->$`)
	markerRe     = regexp.MustCompile(`<!--\s*docscheck`)
)

// blockEndRe matches a line that a paragraph cannot go on after, so that an
// indented line under it starts a code block: a blank line, a heading, a rule,
// a fence, or the end of a comment.
var blockEndRe = regexp.MustCompile("^\\s*$|^ {0,3}#{1,6}(?:\\s|$)|^ {0,3}(?:-{3,}|={3,}|\\*{3,}|_{3,})\\s*$|^```|-->\\s*$")

// indentedRe matches a line indented like code: by four spaces or a tab.
var indentedRe = regexp.MustCompile(`^(?: {4}| {0,3}\t)\s*\S`)

// otherFenceRe matches a fence that codeBlocks does not see: one in a list or a
// quotation, or one of tildes.
var otherFenceRe = regexp.MustCompile("^[\\s>*+-]*(?:\\d+[.)]\\s+)?(?:```|~~~)")

// findingRe matches a finding line of pcm-lint on the file job, and lintNoteRe
// a note, which is not a finding.
var (
	findingRe  = regexp.MustCompile(`^job:(\d+): ((error|warning|advisory): .* \[([a-z-]+)\])$`)
	lintNoteRe = regexp.MustCompile(`^job:(?:\d+:)? note: `)
)

// jobRe matches the file name job at the start of a line of output.
var jobRe = regexp.MustCompile(`(?m)^job:`)

// formatNoteRe matches a note of pcm-fmt on the file job.
var formatNoteRe = regexp.MustCompile(`^job:(\d+): note: (.*)$`)

// publishedLintFlags turns on both optional analyses: errors, warnings and
// advisories are all findings (ADR 0003), and a published example draws none.
var publishedLintFlags = []string{"--extra-warnings", "--external-params"}

// publishedTools holds the runners of the two tools.
type publishedTools struct {
	lint   func(flags []string, input string) (string, error)
	format func(flags []string, input string) (stdout, stderr string, err error)
}

// finding is a finding without its message, whose wording may change.
type finding struct {
	Line        int
	Kind, Check string
}

func (f finding) String() string { return fmt.Sprintf("%d: %s [%s]", f.Line, f.Kind, f.Check) }

// expectation is a finding that a marker names. At is the marker's place, as
// FILE:LINE.
type expectation struct {
	finding
	At string
}

// publishedScript is a script file, or a script block of a page. Its line N is
// line Offset+N of File. Name is what a failure at a marker calls it.
type publishedScript struct {
	File, Name string
	Offset     int
	Text       string
	Expect     []expectation
	Outputs    []shownOutput
}

// shownOutput is a block that shows what pcm-lint prints for a script saved as
// Name. Line is the block's line in the page.
type shownOutput struct {
	Line       int
	Name, Text string
}

// checkPublished checks every script under the directories roots: each .para
// file, and each ```pcm block of a Markdown page. pcm-fmt must leave it
// unchanged with no note but those its markers account for (see checkNotes), and
// pcm-lint must report exactly the findings its markers name, and print what the
// page shows as its output. A file or a code block that cannot be read as
// either is a failure, never skipped. It returns the failures, and what to print
// when there are none.
func checkPublished(roots []string, tools publishedTools) (failures []string, matched string) {
	for _, root := range roots {
		scripts, problems, err := publishedScripts(root)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		failures = append(failures, problems...)
		if len(scripts)+len(problems) == 0 {
			failures = append(failures, root+": no script to check")
		}
		for _, script := range scripts {
			failures = append(failures, checkFormatted(script, tools)...)
			failures = append(failures, checkFindings(script, tools)...)
			failures = append(failures, checkOutputs(script, tools)...)
		}
		matched += fmt.Sprintf("%s: %d scripts are formatted and draw only the findings they are marked with\n", root, len(scripts))
	}
	return failures, matched
}

// publishedScripts returns the scripts under root, and a failure for each file,
// code block or marker that cannot be read.
func publishedScripts(root string) (scripts []*publishedScript, problems []string, err error) {
	files := map[string]*publishedScript{}
	var pages []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		switch filepath.Ext(path) {
		case ".para":
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files[path] = &publishedScript{File: path, Name: entry.Name(), Text: string(text)}
			scripts = append(scripts, files[path])
		case ".md":
			pages = append(pages, path)
		case ".gotmpl": // Hugo makes pages of the docs site from data with it
		default:
			problems = append(problems, path+": neither a .para script nor a .md page, so nothing checks it")
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for _, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			return nil, nil, err
		}
		blocks, pageProblems := pageScripts(page, string(text), files)
		scripts = append(scripts, blocks...)
		problems = append(problems, pageProblems...)
	}
	return scripts, problems, nil
}

// pageScripts returns the script blocks of a page, and adds what its markers
// expect of script files to files, which is keyed by path.
func pageScripts(page, doc string, files map[string]*publishedScript) (scripts []*publishedScript, problems []string) {
	problem := func(line int, format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: ", page, line)+fmt.Sprintf(format, args...))
	}
	const unreadable = "a code block docscheck cannot read: start it at column 0 with ```pcm and end it with ```"
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	blocks := codeBlocks(doc)

	var above []int // the marker lines above, with only blank lines after them
	strayMarkers := func() {
		for _, line := range above {
			problem(line, "a marker with no code block right after it")
		}
		above = nil
	}
	previous, inOtherFence := "", false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch expect := expectRe.FindStringSubmatch(line); {
		case len(blocks) > 0 && blocks[0].Line == i+1:
			block := blocks[0]
			blocks = blocks[1:]
			i += strings.Count(block.Text, "\n") + 1
			if i >= len(lines) {
				problem(block.Line, unreadable)
				return scripts, problems
			}
			if slices.ContainsFunc(above, func(line int) bool { return outputRe.MatchString(lines[line-1]) }) {
				if msg := readOutput(block, lines, above, scripts); msg != nil {
					problem(msg.Line, "%s", msg.Msg)
				}
				above = nil
				break
			}
			script, unread := readBlock(page, block, lines, above)
			if unread != nil {
				problem(unread.Line, "%s", unread.Msg)
			}
			if script != nil {
				scripts = append(scripts, script)
			}
			above = nil
		case expect != nil && expect[1] != "":
			script := files[filepath.Join(filepath.Dir(page), expect[1])]
			if script == nil {
				problem(i+1, "a marker for %s, which is not a script in this directory", expect[1])
				break
			}
			script.Expect = append(script.Expect, readExpectation(page, i+1, expect))
		case expect != nil, notAScriptRe.MatchString(line), outputRe.MatchString(line):
			above = append(above, i+1)
		case markerRe.MatchString(line):
			problem(i+1, "malformed marker: %s", strings.TrimSpace(line))
		case otherFenceRe.MatchString(line):
			if inOtherFence = !inOtherFence; inOtherFence {
				problem(i+1, unreadable)
			}
		case strings.Contains(strings.ToLower(line), "<pre"), startsIndentedBlock(previous, line):
			problem(i+1, unreadable)
		case strings.TrimSpace(line) != "":
			strayMarkers()
		}
		previous = lines[i]
	}
	strayMarkers()
	return scripts, problems
}

// startsIndentedBlock reports whether a line starts a code block written with
// four spaces or a tab instead of a fence.
func startsIndentedBlock(previous, line string) bool {
	return blockEndRe.MatchString(previous) && indentedRe.MatchString(line)
}

// readBlock reads one code block with the markers right above it, given as line
// numbers. It returns no script for a block that is not one.
func readBlock(page string, block codeBlock, lines []string, markers []int) (*publishedScript, *blockProblem) {
	script := &publishedScript{
		File:   page,
		Name:   fmt.Sprintf("the script at line %d", block.Line),
		Offset: block.Line,
		Text:   withLineEnds(block.Text, false),
	}
	notAScript := false
	for _, line := range markers {
		if expect := expectRe.FindStringSubmatch(lines[line-1]); expect != nil {
			script.Expect = append(script.Expect, readExpectation(page, line, expect))
		} else {
			notAScript = true
		}
	}
	switch {
	case notAScript && len(script.Expect) > 0:
		return nil, &blockProblem{markers[len(markers)-1], "a block marked docscheck-not-a-script cannot expect a finding"}
	case notAScript:
		return nil, nil
	case block.Tag != "pcm":
		return nil, &blockProblem{block.Line, "cannot tell whether this code block is a script: tag a script ```pcm, or mark the block docscheck-not-a-script with the reason"}
	}
	return script, nil
}

// readOutput adds a block of output, with the markers right above it given as
// line numbers, to the last of the scripts before it.
func readOutput(block codeBlock, lines []string, markers []int, scripts []*publishedScript) *blockProblem {
	switch {
	case len(markers) > 1:
		return &blockProblem{markers[len(markers)-1], "a block of output cannot carry another marker"}
	case block.Tag != "text":
		return &blockProblem{block.Line, "tag output ```text"}
	case len(scripts) == 0:
		return &blockProblem{block.Line, "output with no script above it"}
	}
	script := scripts[len(scripts)-1]
	name := outputRe.FindStringSubmatch(lines[markers[0]-1])[1]
	script.Outputs = append(script.Outputs, shownOutput{block.Line, name, block.Text})
	return nil
}

// readExpectation reads a match of expectRe.
func readExpectation(page string, line int, match []string) expectation {
	scriptLine, _ := strconv.Atoi(match[2]) // digits; an overflow matches no finding
	return expectation{finding{scriptLine, match[3], match[4]}, fmt.Sprintf("%s:%d", page, line)}
}

// checkFormatted returns a failure at the first line that pcm-fmt changes, and
// one for each of its notes that no marker accounts for.
func checkFormatted(script *publishedScript, tools publishedTools) []string {
	formatted, notes, err := tools.format(nil, script.Text)
	if err != nil {
		return []string{fmt.Sprintf("%s:%d: %v", script.File, script.Offset+1, err)}
	}
	failures := checkNotes(script, notes)
	if formatted == script.Text {
		return failures
	}
	is, want := strings.SplitAfter(script.Text, "\n"), strings.SplitAfter(formatted, "\n")
	i := 0
	for i < len(is)-1 && i < len(want)-1 && is[i] == want[i] {
		i++
	}
	return append([]string{fmt.Sprintf("%s:%d: not formatted: pcm-fmt writes %q for %q", script.File, script.Offset+i+1, want[i], is[i])}, failures...)
}

// checkNotes returns a failure for each note of pcm-fmt that no marker accounts
// for: a line it left alone has not been checked. The fault a marker names can
// be the reason for a note, so each marker accounts for one note on its line.
func checkNotes(script *publishedScript, notes string) []string {
	var failures []string
	markers := slices.Clone(script.Expect)
	for _, line := range outputLines(notes) {
		match := formatNoteRe.FindStringSubmatch(line)
		if match == nil {
			failures = append(failures, fmt.Sprintf("%s:%d: cannot read this output of pcm-fmt: %s", script.File, script.Offset+1, line))
			continue
		}
		scriptLine, _ := strconv.Atoi(match[1])
		if i := slices.IndexFunc(markers, func(marker expectation) bool { return marker.Line == scriptLine }); i >= 0 {
			markers = slices.Delete(markers, i, i+1)
			continue
		}
		failures = append(failures, fmt.Sprintf("%s:%d: unexpected note: %s", script.File, script.Offset+scriptLine, match[2]))
	}
	return failures
}

// outputLines returns the lines of a tool's output that are not empty.
func outputLines(output string) []string {
	return strings.FieldsFunc(output, func(r rune) bool { return r == '\r' || r == '\n' })
}

// checkFindings returns a failure for each finding a marker names that pcm-lint
// does not report, and each one it reports that no marker names.
func checkFindings(script *publishedScript, tools publishedTools) []string {
	stdout, err := tools.lint(publishedLintFlags, script.Text)
	if err != nil {
		return []string{fmt.Sprintf("%s:%d: %v", script.File, script.Offset+1, err)}
	}
	var unexpected []string
	missing := slices.Clone(script.Expect)
	for _, line := range outputLines(stdout) {
		if lintNoteRe.MatchString(line) {
			continue
		}
		match := findingRe.FindStringSubmatch(line)
		if match == nil {
			unexpected = append(unexpected, fmt.Sprintf("%s:%d: cannot read this output of pcm-lint: %s", script.File, script.Offset+1, line))
			continue
		}
		scriptLine, _ := strconv.Atoi(match[1])
		got := finding{scriptLine, match[3], match[4]}
		if i := slices.IndexFunc(missing, func(expect expectation) bool { return expect.finding == got }); i >= 0 {
			missing = slices.Delete(missing, i, i+1)
			continue
		}
		unexpected = append(unexpected, fmt.Sprintf("%s:%d: unexpected finding: %s", script.File, script.Offset+scriptLine, match[2]))
	}
	var failures []string
	for _, expect := range missing {
		failures = append(failures, fmt.Sprintf("%s: missing finding: %s does not draw %s", expect.At, script.Name, expect.finding))
	}
	return append(failures, unexpected...)
}

// checkOutputs returns a failure for each block of output that is not exactly
// what pcm-lint prints for the script, but for the line ends.
func checkOutputs(script *publishedScript, tools publishedTools) []string {
	var failures []string
	for _, shown := range script.Outputs {
		stdout, err := tools.lint(nil, script.Text)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s:%d: %v", script.File, shown.Line, err))
			continue
		}
		// The tool ran on a file named job.
		got := jobRe.ReplaceAllLiteralString(strings.ReplaceAll(stdout, "\r\n", "\n"), shown.Name+":")
		if got != shown.Text {
			failures = append(failures, fmt.Sprintf("%s:%d: pcm-lint prints other output for %s\n--- page ---\n%s--- build ---\n%s",
				script.File, shown.Line, script.Name, shown.Text, got))
		}
	}
	return failures
}
