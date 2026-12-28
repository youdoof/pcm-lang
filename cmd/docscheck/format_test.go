package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const formatGuide = "# Guide\n" +
	"\n## Style\n\n```pcm\nx=1\n```\n\n```pcm\nx = 1\n```\n" +
	"\nWith a note:\n\n```pcm\ngotoLike=1\n```\n\n```pcm\ngotoLike=1\n```\n\n```text\njob:1: note: Left alone.\n```\n" +
	"\n### Width\n\n<!-- docscheck-flags: --indent 2 -->\n\n```pcm\nif a then\nb=1\nendif\n```\n\n```pcm\nif a then\n  b = 1\nendif\n```\n" +
	"\n### Line ends\n\n<!-- docscheck-line-ends: lf -->\n\n```pcm\na=1\nb=2\n```\n\n```pcm\na=1\nb=2\n```\n\n```text\njob:1: note: Bare.\n```\n" +
	"\n## Command line\n\n```sh\npcm-fmt file\n```\n"

func TestFormatExamplesReadBeforeAfterAndNotes(t *testing.T) {
	want := []formatExample{
		{blockSource: blockSource{Line: 5, Section: "## Style"}, Before: "x=1\n", After: "x = 1\n"},
		{blockSource: blockSource{Line: 15, Section: "## Style"}, Before: "gotoLike=1\n", After: "gotoLike=1\n", Notes: "job:1: note: Left alone.\n"},
		{blockSource: blockSource{Line: 31, Section: "### Width", Flags: []string{"--indent", "2"}}, Before: "if a then\nb=1\nendif\n", After: "if a then\n  b = 1\nendif\n"},
		{blockSource: blockSource{Line: 47, Section: "### Line ends", BareLineFeeds: true}, Before: "a=1\nb=2\n", After: "a=1\nb=2\n", Notes: "job:1: note: Bare.\n"},
	}
	for name, doc := range map[string]string{"LF": formatGuide, "CRLF": strings.ReplaceAll(formatGuide, "\n", "\r\n")} {
		got, problems := formatExamples(doc)
		if !reflect.DeepEqual(got, want) || len(problems) != 0 {
			t.Errorf("%s guide: formatExamples() = %+v, %+v\nwant %+v", name, got, problems, want)
		}
	}
}

// Every script and every block of notes in the formatter guide belongs to an
// example that runs, and its tag says which of the two it is. A block that does
// not is a problem, so no example can drop out of the check.
func TestFormatGuideBlocksThatCannotRunAreProblems(t *testing.T) {
	tagged := func(tag, body string) string { return "```" + tag + "\n" + body + "\n```\n\n" }
	block := func(body string) string { return tagged("pcm", body) }
	notes := tagged("text", "job:1: note: a.")
	const stray = "a code block that is not ```pcm, ```text or ```sh, or is indented"
	const script = "a script tagged ```text: tag it ```pcm"
	for _, test := range []struct {
		name, doc string
		want      blockProblem
	}{
		{"a script alone", block("x=1") + "Prose.\n", blockProblem{1, "a script with no formatted script after it"}},
		{"prose between before and after", block("x=1") + "becomes\n\n", blockProblem{1, "a script with no formatted script after it"}},
		{"a third block with no notes", block("x=1") + block("x = 1") + block("y = 1"), blockProblem{9, "the third block of an example holds something other than job: notes"}},
		{"a fourth block", block("x=1") + block("x = 1") + notes + block("y = 1"), blockProblem{13, "more than three blocks with no prose between them"}},
		{"notes where the formatted script belongs", block("x=1") + notes, blockProblem{5, "notes where the formatted script belongs"}},
		{"a script tagged text", tagged("text", "x=1") + block("x = 1"), blockProblem{1, script}},
		{"a formatted script tagged text", block("x=1") + tagged("text", "x = 1") + notes, blockProblem{5, script}},
		{"notes tagged pcm", block("x=1") + block("x = 1") + block("job:1: note: a."), blockProblem{9, "notes tagged ```pcm: tag them ```text"}},
		{"notes alone", notes, blockProblem{1, "notes with no script before them"}},
		{"another fence tag", "```json\n{}\n```\n", blockProblem{1, stray}},
		{"an indented block", "- item:\n\n  ```pcm\n  x=1\n  ```\n", blockProblem{3, stray}},
		{"a command in the middle of an example", block("x=1") + "```sh\npcm-fmt job\n```\n", blockProblem{1, "a script with no formatted script after it"}},
	} {
		examples, problems := formatExamples(test.doc)
		if len(examples) != 0 || !reflect.DeepEqual(problems, []blockProblem{test.want}) {
			t.Errorf("%s: formatExamples() = %+v, %+v, want only the problem %+v", test.name, examples, problems, test.want)
		}
	}
}

// An example matches only when the build prints exactly its formatted script,
// CR LF line ends included, and exactly its notes.
func TestFormatExampleMismatchFails(t *testing.T) {
	plain := formatExample{blockSource: blockSource{Line: 7, Section: "### Width", Flags: []string{"--indent", "2"}}, Before: "x=1\n", After: "x = 1\n"}
	noted, bare := plain, plain
	noted.Notes = "job:1: note: a.\n"
	bare.BareLineFeeds = true
	for _, test := range []struct {
		name           string
		example        formatExample
		stdout, stderr string
		fails          bool
	}{
		{"exact match", plain, "x = 1\r\n", "", false},
		{"another script", plain, "x=1\r\n", "", true},
		{"a lost carriage return", plain, "x = 1\n", "", true},
		{"a note the guide does not show", plain, "x = 1\r\n", "job:1: note: a.\n", true},
		{"the note the guide shows", noted, "x = 1\r\n", "job:1: note: a.\n", false},
		{"another note", noted, "x = 1\r\n", "job:1: note: b.\n", true},
		{"no note", noted, "x = 1\r\n", "", true},
		{"bare line feeds kept", bare, "x = 1\n", "", false},
		{"bare line feeds changed", bare, "x = 1\r\n", "", true},
	} {
		var gotFlags []string
		var gotInput string
		run := func(flags []string, input string) (string, string, error) {
			gotFlags, gotInput = flags, input
			return test.stdout, test.stderr, nil
		}
		failures := checkFormatExamples("guide.md", []formatExample{test.example}, run)
		if (len(failures) == 1) != test.fails || len(failures) > 1 {
			t.Errorf("%s: failures = %q, want one: %v", test.name, failures, test.fails)
		}
		if test.fails && len(failures) == 1 && !strings.HasPrefix(failures[0], "guide.md:7: ") {
			t.Errorf("%s: failure %q does not name the example's line", test.name, failures[0])
		}
		wantInput := "x=1\r\n"
		if test.example.BareLineFeeds {
			wantInput = "x=1\n"
		}
		if !reflect.DeepEqual(gotFlags, plain.Flags) || gotInput != wantInput {
			t.Errorf("%s: ran with flags %q input %q", test.name, gotFlags, gotInput)
		}
	}
}

func TestFormatExampleWhoseRunFailsFails(t *testing.T) {
	run := func([]string, string) (string, string, error) { return "", "", errors.New("exit status 2") }
	failures := checkFormatExamples("guide.md", []formatExample{{blockSource: blockSource{Line: 7}}}, run)
	if len(failures) != 1 || !strings.Contains(failures[0], "exit status 2") {
		t.Errorf("failures = %q, want the run's error", failures)
	}
}

func TestFormatGuideFailsWithoutExamples(t *testing.T) {
	run := func([]string, string) (string, string, error) { return "", "", nil }
	for doc, want := range map[string]string{
		"# Guide\n":          "guide.md: no example to run",
		"```pcm\nx=1\n```\n": "guide.md:1: a script with no formatted script after it",
	} {
		if failures, _ := checkFormatGuide("guide.md", doc, run); !reflect.DeepEqual(failures, []string{want}) {
			t.Errorf("checkFormatGuide(%q) = %q, want %q", doc, failures, want)
		}
	}
}

func TestRealFormatGuideHasOnlyWholeExamples(t *testing.T) {
	examples, problems := formatExamples(string(mustRead(t, "../../docs/fmt.md")))
	if len(examples) == 0 || len(problems) != 0 {
		t.Errorf("the real guide has %d examples and the problems %+v", len(examples), problems)
	}
}
