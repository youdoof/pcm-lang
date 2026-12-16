package main

import (
	"reflect"
	"strings"
	"testing"
)

const flagGuide = "# Guide\n" +
	"\n## Control flow\n\n### Plain rule (error)\n\n```text\nfor i = 1 to 3\n```\n\n```text\njob:1: error: plain.\n```\n" +
	"\n## Expressions\n\n### Surplus closer (warning)\n\n<!-- docscheck-flags: -x -->\n\n```text\ntotal = 3)\n```\n\n```text\njob:1: warning: surplus.\n```\n" +
	"\n### After the marked rule (warning)\n\n```text\na = 1\n```\n\n```text\njob:1: warning: unmarked.\n```\n" +
	"\n## Extra warnings (`--extra-warnings`)\n\n### Extra rule (warning)\n\n```text\nb = 2\n```\n\n```text\njob:1: warning: extra.\n```\n" +
	"\n## The external-parameter advisory (`--external-params`)\n\n### Advisory (external-params)\n\n```text\nc = d\n```\n\n```text\njob:1: advisory: external.\n```\n" +
	"\n## Coverage notes (`--verbose`)\n\n```text\ne = 5\n```\n\n```text\njob: note: verbose.\n```\n"

func TestExampleFlagsFollowTopLevelSectionAndMarker(t *testing.T) {
	pairs := examplePairs(flagGuide)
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
	lf := examplePairs(flagGuide)
	crlf := examplePairs(strings.ReplaceAll(flagGuide, "\n", "\r\n"))
	if !reflect.DeepEqual(lf, crlf) {
		t.Errorf("CRLF pairs = %+v, want %+v", crlf, lf)
	}
}

func TestOnlyAdjacentInputOutputBlocksPair(t *testing.T) {
	doc := "## Control flow\n\n" +
		// Prose between the blocks breaks the pair.
		"```text\na = 1\n```\n\nSome prose.\n\n```text\njob:1: error: x.\n```\n\n" +
		// An output block alone is not a pair.
		"```text\njob:2: error: y.\n```\n\n" +
		// A non-text fence is not an input.
		"```pcm\nb = 2\n```\n\n```text\njob:1: error: z.\n```\n\n" +
		// An indented fence (inside a list item) is not a pair.
		"- item:\n\n  ```text\n  c = 3\n  ```\n\n  ```text\n  job:1: error: w.\n  ```\n"
	if pairs := examplePairs(doc); len(pairs) != 0 {
		t.Errorf("examplePairs() = %+v, want none", pairs)
	}
}

func TestExampleMismatchFails(t *testing.T) {
	pairs := []examplePair{{Line: 7, Section: "### Rule (error)", Flags: []string{"-x"}, Input: "a = 1\n", Output: "job:1: error: x.\n"}}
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
		if !reflect.DeepEqual(gotFlags, []string{"-x"}) || gotInput != "a = 1\n" {
			t.Errorf("%s: ran with flags %q input %q", test.name, gotFlags, gotInput)
		}
	}
}

func TestRealGuideHasExamplePairs(t *testing.T) {
	pairs := examplePairs(string(mustRead(t, "../../docs/lint.md")))
	if len(pairs) < 80 {
		t.Errorf("found %d example pairs in the real guide, want at least 80", len(pairs))
	}
}
