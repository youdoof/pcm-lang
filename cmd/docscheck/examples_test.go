package main

import (
	"reflect"
	"strings"
	"testing"
)

const flagGuide = "# Guide\n" +
	"\n## Control flow\n\n### Plain rule (error)\n\n```pcm\nfor i = 1 to 3\n```\n\n```text\njob:1: error: plain.\n```\n" +
	"\n## Expressions\n\n### Surplus closer (warning)\n\n<!-- docscheck-flags: -x -->\n\n```pcm\ntotal = 3)\n```\n\n```text\njob:1: warning: surplus.\n```\n" +
	"\n### After the marked rule (warning)\n\n```pcm\na = 1\n```\n\n```text\njob:1: warning: unmarked.\n```\n" +
	"\n## Extra warnings (`--extra-warnings`)\n\n### Extra rule (warning)\n\n```pcm\nb = 2\n```\n\n```text\njob:1: warning: extra.\n```\n" +
	"\n## The external-parameter advisory (`--external-params`)\n\n### Advisory (external-params)\n\n```pcm\nc = d\n```\n\n```text\njob:1: advisory: external.\n```\n" +
	"\n## Coverage notes (`--verbose`)\n\n```pcm\ne = 5\n```\n\n```text\njob: note: verbose.\n```\n"

func TestExampleFlagsFollowTopLevelSectionAndMarker(t *testing.T) {
	pairs, _ := examplePairs(flagGuide)
	var got [][]string
	for _, pair := range pairs {
		got = append(got, pair.Flags)
	}
	want := [][]string{nil, {"-x"}, nil, {"-x"}, {"-e"}, {"--verbose"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("flags = %q, want %q", got, want)
	}
	if pairs[1].Input != "total = 3)\n" || pairs[1].Output != "job:1: warning: surplus.\n" {
		t.Errorf("pair 1 = %+v, want the surplus-closer input and output", pairs[1])
	}
}

func TestCRLFGuideReadsLikeLF(t *testing.T) {
	lf, _ := examplePairs(flagGuide)
	crlf, _ := examplePairs(strings.ReplaceAll(flagGuide, "\n", "\r\n"))
	if !reflect.DeepEqual(lf, crlf) {
		t.Errorf("CRLF pairs = %+v, want %+v", crlf, lf)
	}
}

func TestOnlyAdjacentInputOutputBlocksPair(t *testing.T) {
	doc := "## Control flow\n\n" +
		// Prose between the blocks breaks the pair.
		"```pcm\na = 1\n```\n\nSome prose.\n\n```text\njob:1: error: x.\n```\n\n" +
		// An output block alone is not a pair.
		"```text\njob:2: error: y.\n```\n\n" +
		// A block that is not tagged as a script is not an input.
		"```text\nb = 2\n```\n\n```text\njob:1: error: z.\n```\n\n" +
		// An indented fence (inside a list item) is not a pair.
		"- item:\n\n  ```pcm\n  c = 3\n  ```\n\n  ```text\n  job:1: error: w.\n  ```\n"
	if pairs, problems := examplePairs(doc); len(pairs) != 0 || len(problems) != 0 {
		t.Errorf("examplePairs() = %+v, %+v, want none", pairs, problems)
	}
}

func TestExampleMismatchFails(t *testing.T) {
	pairs := []examplePair{{blockSource: blockSource{Line: 7, Section: "### Rule (error)", Flags: []string{"-x"}}, Input: "a = 1\n", Output: "job:1: error: x.\n"}}
	tests := []struct {
		name string
		got  string
		want int
	}{
		{"exact match", "job:1: error: x.\n", 0},
		{"CRLF output matches", "job:1: error: x.\r\n", 0},
		{"different finding", "job:1: error: y.\n", 1},
		{"extra finding is not a subset match", "job:1: error: x.\njob:2: warning: z.\n", 1},
		{"silent run", "", 1},
	}
	for _, test := range tests {
		var gotFlags []string
		var gotInput string
		run := func(flags []string, input string) (string, error) {
			gotFlags, gotInput = flags, input
			return test.got, nil
		}
		failures := checkExamples("guide.md", pairs, run)
		if len(failures) != test.want {
			t.Errorf("%s: checkExamples() = %q, want %d failures", test.name, failures, test.want)
		}
		if test.want == 1 && !strings.HasPrefix(failures[0], "guide.md:7: ") {
			t.Errorf("%s: failure %q does not name the example's line", test.name, failures[0])
		}
		if !reflect.DeepEqual(gotFlags, []string{"-x"}) || gotInput != "a = 1\r\n" {
			t.Errorf("%s: ran with flags %q input %q", test.name, gotFlags, gotInput)
		}
	}
}

// The real guide has pairs, none of its output blocks is malformed, and every
// flag section in topLevelFlags still names a section that holds examples, so
// renaming one cannot silently run its examples without the flag.
func TestRealGuideHasExamplePairs(t *testing.T) {
	pairs, problems := examplePairs(string(mustRead(t, "../../docs/lint.md")))
	if len(pairs) == 0 {
		t.Fatal("found no example pairs in the real guide")
	}
	if len(problems) != 0 {
		t.Errorf("malformed output blocks in the real guide: %+v", problems)
	}
	if problems := tagProblems(string(mustRead(t, "../../docs/lint.md"))); len(problems) != 0 {
		t.Errorf("wrong block tags in the real guide: %+v", problems)
	}
	for name, flags := range topLevelFlags {
		found := false
		for _, pair := range pairs {
			if reflect.DeepEqual(pair.Flags, flags) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no example in the real guide runs with %q; is the %q section still there?", flags, name)
		}
	}
}

func TestFlagsComeFromTheTopLevelSectionName(t *testing.T) {
	pair := "\n```pcm\na = 1\n```\n\n```text\njob:1: error: x.\n```\n"
	tests := []struct {
		heading string
		want    []string
	}{
		{"## Extra warnings", []string{"-x"}},
		{"## Extra warnings (`--extra-warnings`)", []string{"-x"}},
		{"## The external-parameter advisory", []string{"-e"}},
		{"## Coverage notes (`--verbose`)", []string{"--verbose"}},
		// A heading that only mentions a flag is not that flag's section.
		{"## Combining `--extra-warnings` with other flags", nil},
		{"## Why `--verbose` exists", nil},
	}
	for _, test := range tests {
		pairs, _ := examplePairs(test.heading + "\n" + pair)
		if len(pairs) != 1 || !reflect.DeepEqual(pairs[0].Flags, test.want) {
			t.Errorf("examplePairs(%q) = %+v, want one pair with flags %q", test.heading, pairs, test.want)
		}
	}
}

func TestOutputBlockMustBeAllFindingLines(t *testing.T) {
	doc := "## Control flow\n\n" +
		// A blank line inside an output block is fine.
		"```pcm\na = 1\n```\n\n```text\njob:1: error: x.\n\njob:2: error: y.\n```\n\n" +
		// Line 17: an output block with a stray line after a finding.
		"```pcm\nb = 2\n```\n\n```text\njob:1: error: x.\nstray prose\n```\n\n" +
		// Line 26: a stray line before the finding.
		"```pcm\nc = 3\n```\n\n```text\nstray prose\njob:1: error: x.\n```\n"
	pairs, problems := examplePairs(doc)
	if len(pairs) != 1 || pairs[0].Output != "job:1: error: x.\n\njob:2: error: y.\n" {
		t.Errorf("pairs = %+v, want only the first example", pairs)
	}
	want := []blockProblem{{Line: 17, Msg: "output block mixes job: finding lines with other lines"}, {Line: 26, Msg: "output block mixes job: finding lines with other lines"}}
	if !reflect.DeepEqual(problems, want) {
		t.Errorf("problems = %+v, want %+v", problems, want)
	}
}

// An example's input runs with CR LF line ends, the line end CALYPSO reads,
// unless a line-end marker in its heading section keeps its bare line feeds.
// The marker lasts until the next heading.
func TestLineEndMarkerKeepsBareLineFeeds(t *testing.T) {
	doc := "## Line ends\n\n### Bare line feed (error)\n\n<!-- docscheck-line-ends: lf -->\n\n" +
		"```pcm\na = 1\nb = 2\n```\n\n```text\njob:2: error: merged.\n```\n\n" +
		"### Next rule (error)\n\n```pcm\nc = 3\nd = 4\n```\n\n```text\njob:1: error: x.\n```\n"
	pairs, problems := examplePairs(doc)
	if len(pairs) != 2 || len(problems) != 0 {
		t.Fatalf("examplePairs() = %+v, %+v, want two pairs", pairs, problems)
	}
	var inputs []string
	run := func(flags []string, input string) (string, error) {
		inputs = append(inputs, input)
		return "", nil
	}
	checkExamples("guide.md", pairs, run)
	want := []string{"a = 1\nb = 2\n", "c = 3\r\nd = 4\r\n"}
	if !reflect.DeepEqual(inputs, want) {
		t.Errorf("inputs = %q, want %q", inputs, want)
	}
}

// Every fenced block of the linter guide is a script tagged pcm or output
// tagged text, in a list too, so the site colors the scripts and no example
// drops out of the check through its tag.
func TestLinterGuideBlockTags(t *testing.T) {
	const (
		script = "a script tagged ```text: tag it ```pcm, or mark the block docscheck-not-a-script with the reason"
		output = "output tagged ```pcm: tag it ```text"
		other  = "a code block that is not ```pcm, ```text or ```sh"
	)
	for _, test := range []struct {
		name, doc string
		want      []blockProblem
	}{
		{"an example", "```pcm\na = 1\n```\n\n```text\njob:1: error: x.\n```\n", nil},
		{"output with a note and another file name", "```text\nscript:2: error: x.\n\njob: note: y.\n```\n", nil},
		{"a script in a list", "- item:\n\n  ```pcm\n  a = 1\n  ```\n", nil},
		{"a command", "```sh\npcm-lint job\n```\n", nil},
		{"prose that starts with a fence", "```text starts this line of prose.\n\n```pcm\na = 1\n```\n", nil},
		{"text that is not PCM, marked", "<!-- docscheck-not-a-script: a letter -->\n\n```text\nDear colleague,\n```\n", nil},

		{"a script tagged text", "```text\na = 1\n```\n\n```text\njob:1: error: x.\n```\n", []blockProblem{{1, script}}},
		{"a script in a list tagged text", "- item:\n\n  ```text\n  a = 1\n  ```\n", []blockProblem{{3, script}}},
		{"a script after a marked block", "<!-- docscheck-not-a-script: a letter -->\n```text\nDear colleague,\n```\n\n```text\na = 1\n```\n", []blockProblem{{6, script}}},
		{"a marker with prose after it", "<!-- docscheck-not-a-script: a letter -->\nProse.\n\n```text\na = 1\n```\n", []blockProblem{{4, script}}},
		{"output tagged pcm", "```pcm\na = 1\n```\n\n```pcm\njob:1: error: x.\n```\n", []blockProblem{{5, output}}},
		{"no tag", "```\na = 1\n```\n", []blockProblem{{1, other}}},
		{"another tag", "```json\n{}\n```\n", []blockProblem{{1, other}}},
	} {
		for ends, doc := range map[string]string{"LF": test.doc, "CRLF": strings.ReplaceAll(test.doc, "\n", "\r\n")} {
			if got := tagProblems(doc); !reflect.DeepEqual(got, test.want) {
				t.Errorf("%s, %s: tagProblems() = %+v, want %+v", test.name, ends, got, test.want)
			}
		}
	}
}

func TestLinterGuideCheckReportsTags(t *testing.T) {
	failures, _ := checkLintGuide("guide.md", "# Guide\n\n```text\na = 1\n```\n", "")
	found := false
	for _, failure := range failures {
		found = found || strings.HasPrefix(failure, "guide.md:3: a script tagged ```text")
	}
	if !found {
		t.Errorf("checkLintGuide() = %q, want the script's tag among the failures", failures)
	}
}
