package main

import (
	"strings"
	"testing"

	"pcm-lang/internal/lint"
)

// The anchors are the ones GitHub gives the headings: lower case, no
// punctuation but hyphens and underscores, each space a hyphen, and a number
// after a repeated one.
func TestGuideSections(t *testing.T) {
	guide := "# Guide\n\n" +
		"```text starts this line of prose.\n\n" +
		"### `for`/`next` index mismatch (error)\n\nCheck name: `next-index-mismatch`\n\nText.\n\n" +
		"```sh\n# a comment, not a heading\n```\n\n" +
		"### First-`=` split (error)\n\nCheck name: `first-equals-split`\n\n" +
		"## Some_name\n\n" +
		"### Twice\n\n### Twice\n\nCheck name: `second`\n\n" +
		"## The advisory (`--flag`)\n\nCheck name: `the-advisory`\n"
	want := []section{
		{"next-index-mismatch", "fornext-index-mismatch-error"},
		{"first-equals-split", "first--split-error"},
		{"second", "twice-1"},
		{"the-advisory", "the-advisory---flag"},
	}
	for ends, text := range map[string]string{"LF": guide, "CR LF": strings.ReplaceAll(guide, "\n", "\r\n")} {
		got := guideSections(text)
		if len(got) != len(want) {
			t.Fatalf("%s: sections = %v, want %v", ends, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: section %d = %v, want %v", ends, i, got[i], want[i])
			}
		}
	}
}

// Every check the linter can print has an address in the extension's table.
func TestEveryCheckHasAnAddress(t *testing.T) {
	files, err := generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	table := string(files["editors/vscode/src/guide-anchors.ts"])
	for _, check := range lint.Checks {
		if !strings.Contains(table, "\n  \""+string(check)+"\": \"") {
			t.Errorf("no address for %s", check)
		}
	}
}

func TestReadGuideMissing(t *testing.T) {
	if _, err := readGuide("no-such-guide.md"); err == nil {
		t.Error("readGuide with no guide returned no error")
	}
}
