package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The markers of the published examples, HTML comments that no reader of the
// page sees. Each stands on a line of its own at column 0.
//
//	<!- - docscheck-expect: 2: error [unclosed-block] - ->
//	<!- - docscheck-expect NAME.para: 2: error [unclosed-block] - ->
//	<!- - docscheck-not-a-script: a syntax template - ->
//
// (without the spaces inside the dashes). The first names a finding that the
// code block right below must draw: the line in the script, the kind and the
// check name. A block with several findings carries one marker for each. The
// second does the same for a script file in the page's directory, and may
// stand anywhere in the page. The third, with its reason, takes the block
// right below out of the check.
var (
	expectRe     = regexp.MustCompile(`^<!-- docscheck-expect(?: ([^\s:]+\.para))?: (\d+): (error|warning|advisory) \[([a-z-]+)\] -->$`)
	notAScriptRe = regexp.MustCompile(`^<!-- docscheck-not-a-script: \S.* -->$`)
	markerRe     = regexp.MustCompile(`<!--\s*docscheck`)
)

// otherFenceRe matches a fence that codeBlocks does not see: one in a list or a
// quotation, or one of tildes.
var otherFenceRe = regexp.MustCompile("^[\\s>*+-]*(?:\\d+[.)]\\s+)?(?:```|~~~)")

// findingRe matches a finding line of pcm-lint on the file job, and lintNoteRe
// a note, which is not a finding.
var (
	findingRe  = regexp.MustCompile(`^job:(\d+): ((error|warning|advisory): .* \[([a-z-]+)\])$`)
	lintNoteRe = regexp.MustCompile(`^job:(?:\d+:)? note: `)
)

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
}

// checkPublished checks every script under the directories roots: each .para
// file, and each ```text block of a Markdown page. pcm-fmt must leave it
// unchanged, and pcm-lint must report exactly the findings its markers name. A
// file or a code block that cannot be read as either is a failure, never
// skipped. It returns the failures, and what to print when there are none.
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
	const unreadable = "a code block docscheck cannot read: start it at column 0 with ```text and end it with ```"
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
		switch file := expectRe.FindStringSubmatch(line); {
		case len(blocks) > 0 && blocks[0].Line == i+1:
			block := blocks[0]
			blocks = blocks[1:]
			i += strings.Count(block.Text, "\n") + 1
			if i >= len(lines) {
				problem(block.Line, unreadable)
				return scripts, problems
			}
			script, blockProblem := readBlock(page, block, lines, above)
			if blockProblem != nil {
				problem(blockProblem.Line, "%s", blockProblem.Msg)
			}
			if script != nil {
				scripts = append(scripts, script)
			}
			above = nil
		case file != nil && file[1] != "":
			script := files[filepath.Join(filepath.Dir(page), file[1])]
			if script == nil {
				problem(i+1, "a marker for %s, which is not a script in this directory", file[1])
				break
			}
			script.Expect = append(script.Expect, readExpectation(page, i+1, file))
		case file != nil, notAScriptRe.MatchString(line):
			above = append(above, i+1)
		case markerRe.MatchString(line):
			problem(i+1, "malformed marker: %s", strings.TrimSpace(line))
		case otherFenceRe.MatchString(line):
			if inOtherFence = !inOtherFence; inOtherFence {
				problem(i+1, unreadable)
			}
		case strings.Contains(line, "<pre"), startsIndentedBlock(previous, line):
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
	return strings.TrimSpace(previous) == "" && strings.TrimSpace(line) != "" &&
		(strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t"))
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
	case block.Tag == "sh" && len(markers) > 0:
		return nil, &blockProblem{markers[0], "a marker on a command block"}
	case block.Tag == "sh":
		return nil, nil
	case block.Tag != "text":
		return nil, &blockProblem{block.Line, "cannot tell whether this code block is a script: tag a script ```text, or mark the block docscheck-not-a-script with the reason"}
	}
	return script, nil
}

// readExpectation reads a match of expectRe.
func readExpectation(page string, line int, match []string) expectation {
	scriptLine, _ := strconv.Atoi(match[2]) // digits; an overflow matches no finding
	return expectation{finding{scriptLine, match[3], match[4]}, fmt.Sprintf("%s:%d", page, line)}
}

// checkFormatted returns a failure at the first line that pcm-fmt changes. Its
// notes do not count: they say what it left alone.
func checkFormatted(script *publishedScript, tools publishedTools) []string {
	formatted, _, err := tools.format(nil, script.Text)
	if err != nil {
		return []string{fmt.Sprintf("%s:%d: %v", script.File, script.Offset+1, err)}
	}
	if formatted == script.Text {
		return nil
	}
	is, want := strings.SplitAfter(script.Text, "\n"), strings.SplitAfter(formatted, "\n")
	i := 0
	for i < len(is)-1 && i < len(want)-1 && is[i] == want[i] {
		i++
	}
	return []string{fmt.Sprintf("%s:%d: not formatted: pcm-fmt writes %q for %q", script.File, script.Offset+i+1, want[i], is[i])}
}

// checkFindings returns a failure for each finding a marker names that pcm-lint
// does not report, and each one it reports that no marker names.
func checkFindings(script *publishedScript, tools publishedTools) []string {
	stdout, err := tools.lint(publishedLintFlags, script.Text)
	if err != nil {
		return []string{fmt.Sprintf("%s:%d: %v", script.File, script.Offset+1, err)}
	}
	var unexpected []string
	missing := append([]expectation{}, script.Expect...)
	for _, line := range strings.Split(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n") {
		if line == "" || lintNoteRe.MatchString(line) {
			continue
		}
		match := findingRe.FindStringSubmatch(line)
		if match == nil {
			unexpected = append(unexpected, fmt.Sprintf("%s:%d: cannot read this output of pcm-lint: %s", script.File, script.Offset+1, line))
			continue
		}
		scriptLine, _ := strconv.Atoi(match[1])
		got := finding{scriptLine, match[3], match[4]}
		if i := indexOf(missing, got); i >= 0 {
			missing = append(missing[:i], missing[i+1:]...)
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

func indexOf(expected []expectation, got finding) int {
	for i, expect := range expected {
		if expect.finding == got {
			return i
		}
	}
	return -1
}
