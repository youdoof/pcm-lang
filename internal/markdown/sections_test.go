package markdown

import (
	"slices"
	"strings"
	"testing"
)

// The anchors are the ones GitHub gives the headings: lower case, no
// punctuation but hyphens and underscores, each space a hyphen, and a number
// after a repeated one.
func TestSections(t *testing.T) {
	page := "Above.\n" +
		"```text starts this line of prose.\n\n" +
		"# `for`/`next` mismatch (error)\n\n" +
		"```sh\n# a comment, not a heading\n```\n" +
		"## Some_name\n" +
		"### Twice\n" +
		"### Twice\nText.\n"
	want := []Section{
		{Line: 0, Level: 0, Lines: []Line{{1, "Above.", false}, {2, "```text starts this line of prose.", false}, {3, "", false}}},
		{Line: 4, Level: 1, Heading: "`for`/`next` mismatch (error)", Anchor: "fornext-mismatch-error", Lines: []Line{
			{5, "", false}, {6, "```sh", true}, {7, "# a comment, not a heading", true}, {8, "```", false}}},
		{Line: 9, Level: 2, Heading: "Some_name", Anchor: "some_name"},
		{Line: 10, Level: 3, Heading: "Twice", Anchor: "twice"},
		{Line: 11, Level: 3, Heading: "Twice", Anchor: "twice-1", Lines: []Line{{12, "Text.", false}, {13, "", false}}},
	}
	for ends, text := range map[string]string{"LF": page, "CR LF": strings.ReplaceAll(page, "\n", "\r\n")} {
		if got := Sections(text); !slices.EqualFunc(got, want, func(a, b Section) bool {
			return a.Level == b.Level && a.Heading == b.Heading && a.Anchor == b.Anchor && a.Line == b.Line && slices.Equal(a.Lines, b.Lines)
		}) {
			t.Errorf("%s: sections = %+v\nwant %+v", ends, got, want)
		}
	}
}

func TestUnits(t *testing.T) {
	units := Units("Above.\n# Guide\nText.\n## Rules\n#### Small\nMore.\n### Last\n")
	var got []string
	for _, u := range units {
		var parts []string
		for _, s := range u.Sections {
			parts = append(parts, s.Anchor)
		}
		got = append(got, u.Anchor+"="+strings.Join(parts, "+"))
	}
	if want := []string{"=", "guide=guide", "rules=rules+small", "last=last"}; !slices.Equal(got, want) {
		t.Errorf("Units = %q, want %q", got, want)
	}
}
