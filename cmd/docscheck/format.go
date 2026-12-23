package main

import (
	"fmt"
	"strings"
)

// formatExample is one example of the formatter guide: a text block with a
// script, a text block with that script formatted, and, when pcm-fmt prints
// notes on it, a text block with the notes, with only whitespace between them.
// Line is the first fence's line number.
type formatExample struct {
	Line          int
	Section       string
	Flags         []string
	BareLineFeeds bool
	Before        string
	After         string
	Notes         string
}

const strayBlock = "a code block that is neither ```text nor ```sh, or is indented"

// checkFormatGuide returns the formatter guide's failures, and the line to
// print when there are none.
func checkFormatGuide(guide, doc string, run func(flags []string, input string) (stdout, stderr string, err error)) (failures []string, matched string) {
	examples, problems := formatExamples(doc)
	failures = append(problemLines(guide, problems), checkFormatExamples(guide, examples, run)...)
	if len(failures) == 0 && len(examples) == 0 {
		failures = []string{guide + ": no example to run"}
	}
	return failures, fmt.Sprintf("%s: %d examples match the build\n", guide, len(examples))
}

// formatExamples returns every example in the formatter guide, in document
// order. Commands go in ```sh blocks. Any other block that is not part of an
// example is a problem, because nothing would check it.
func formatExamples(doc string) ([]formatExample, []blockProblem) {
	var examples []formatExample
	problems := indentedBlocks(doc)
	blocks := codeBlocks(doc)
	for i := 0; i < len(blocks); {
		switch blocks[i].Tag {
		case "text":
			end := i + 1
			for end < len(blocks) && blocks[end].Tag == "text" && blocks[end].Adjacent {
				end++
			}
			if example, problem := readExample(blocks[i:end]); problem == nil {
				examples = append(examples, example)
			} else {
				problems = append(problems, *problem)
			}
			i = end
		case "sh":
			i++
		default:
			problems = append(problems, blockProblem{blocks[i].Line, strayBlock})
			i++
		}
	}
	return examples, problems
}

// readExample reads neighboring text blocks as one example.
func readExample(blocks []codeBlock) (formatExample, *blockProblem) {
	first := blocks[0]
	if len(blocks) == 1 {
		return formatExample{}, &blockProblem{first.Line, "a script with no formatted script after it"}
	}
	if len(blocks) > 3 {
		return formatExample{}, &blockProblem{blocks[3].Line, "more than three blocks with no prose between them"}
	}
	if notes, _ := findingLines(blocks[1].Text); notes {
		return formatExample{}, &blockProblem{blocks[1].Line, "notes where the formatted script belongs"}
	}
	example := formatExample{
		Line:          first.Line,
		Section:       first.Section,
		Flags:         first.Flags,
		BareLineFeeds: first.BareLineFeeds,
		Before:        first.Text,
		After:         blocks[1].Text,
	}
	if len(blocks) == 3 {
		if notes, _ := findingLines(blocks[2].Text); !notes {
			return formatExample{}, &blockProblem{blocks[2].Line, "the third block of an example holds something other than job: notes"}
		}
		example.Notes = blocks[2].Text
	}
	return example, nil
}

// indentedBlocks returns a problem for each fenced block that does not start
// at column 0, which codeBlocks does not see.
func indentedBlocks(doc string) []blockProblem {
	var problems []blockProblem
	open := false
	for i, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "```") || !strings.HasPrefix(strings.TrimSpace(line), "```") {
			continue
		}
		if open = !open; open {
			problems = append(problems, blockProblem{i + 1, strayBlock})
		}
	}
	return problems
}

// checkFormatExamples runs each example's script with its flags and returns
// one failure per example whose output is not exactly the guide's: the
// formatted script, its line ends included, on stdout, and the notes on
// stderr.
func checkFormatExamples(filename string, examples []formatExample, run func(flags []string, input string) (stdout, stderr string, err error)) []string {
	var failures []string
	for _, example := range examples {
		fail := func(format string, args ...any) {
			failures = append(failures, fmt.Sprintf("%s:%d: example in %q: ", filename, example.Line, example.Section)+fmt.Sprintf(format, args...))
		}
		stdout, stderr, err := run(example.Flags, withLineEnds(example.Before, example.BareLineFeeds))
		if err != nil {
			fail("%v", err)
			continue
		}
		if want := withLineEnds(example.After, example.BareLineFeeds); stdout != want || stderr != example.Notes {
			fail("flags %q: differs from the build\n--- guide ---\n%q\n%s--- build ---\n%q\n%s", example.Flags, want, example.Notes, stdout, stderr)
		}
	}
	return failures
}
