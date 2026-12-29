package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

const functionsPage = "## Operators\n\n" + header +
	"| `not` | — | — | Logical operator | “Logical operators” (p. 1-63) | Observed in CALYPSO | — |\n" +
	"\n## String Handling\n\n" + header +
	"| `inStr` | `inStr([startIndex], text, search)`<br>`inStr(text, search)` | Position of a match. | String | “A section” (p. 1-65) | Observed in CALYPSO | A [note](expressions.md#x). |\n" +
	"| `unknownOne` | — | — | String | — | Neither label | — |\n" +
	"\n## Conditions / Loops\n\n" + header +
	"| `for_next` | — | — | Loop | “A section” (p. 1-70) | Documented | — |\n" +
	"\n## Private\n\n" + header +
	"| `ran` | — | Did run. | Private | — | Observed in CALYPSO | — |\n"

// The site gets every function with evidence, with what its row says. Names
// without evidence, word operators and block names have no page.
func TestSiteFunctions(t *testing.T) {
	functions, err := vocabulary.ParseFunctions(functionsPage)
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(pages{functions: functions})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Functions []map[string]any }
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Functions) != 2 || got.Functions[0]["name"] != "inStr" || got.Functions[1]["name"] != "ran" {
		t.Fatalf("functions = %v, want inStr and ran", got.Functions)
	}
	inStr := got.Functions[0]
	for key, want := range map[string]string{
		"description": "Position of a match.",
		"group":       "String Handling",
		"citation":    "“A section” (p. 1-65)",
		"status":      "Observed in CALYPSO",
		"notes":       "A [note](expressions.md#x).",
	} {
		if inStr[key] != want {
			t.Errorf("%s = %v, want %q", key, inStr[key], want)
		}
	}
	calls, _ := inStr["calls"].([]any)
	if !slices.Equal(calls, []any{"inStr([startIndex], text, search)", "inStr(text, search)"}) {
		t.Errorf("calls = %v", inStr["calls"])
	}
	if calls, ok := got.Functions[1]["calls"].([]any); !ok || len(calls) != 0 {
		t.Errorf("calls of a row without one = %v, want an empty list", got.Functions[1]["calls"])
	}
}

// The list of all functions gets every name of the page in the page's order,
// below its group: a name with a page of its own with its description, any
// other with its notes. A heading above smaller groups is a group without names.
func TestSiteGroups(t *testing.T) {
	page := "# Built-in functions\n\nAn introduction.\n\n## How to read\n\nText.\n\n" +
		"## Operators\n\n<sub>In the manual: “Logical operators”</sub>\n\nSee the [keywords](keywords.md).\n\n" + header +
		"| `not` | — | — | Logical operator | “Logical operators” (p. 1-63) | Observed in CALYPSO | A note. |\n" +
		"\n## String Handling\n\n" + header +
		"| [`val`](functions/val.md) | `val(text)` | Number in a text. | String | “A section” (p. 1-65) | Documented | Not in the list. |\n" +
		"| `asc` | — | — | String | — | Neither label | See `val`. |\n" +
		"\n## Conditions / Loops\n\n" + header +
		"| `for_next` | — | — | Loop | “A section” (p. 1-70) | Documented | — |\n" +
		"\n## Not in the List\n\nNo group.\n\n### Private\n\n" + header +
		"| `ran` | — | Did run. | Private | — | Observed in CALYPSO | — |\n" +
		"\n## Counts\n\n| Group | Names |\n| --- | --- |\n| Operators | 1 |\n"
	path := filepath.Join(t.TempDir(), "functions.md")
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(page, "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, err := readGroups(path)
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(pages{groups: groups})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Groups []siteGroup }
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	want := []siteGroup{
		{"Operators", 2, "<sub>In the manual: “Logical operators”</sub>\n\nSee the [keywords](keywords.md).", []siteName{
			{"not", "A note.", "page", "Observed in CALYPSO", "/reference/keywords#operators"},
		}},
		{"String Handling", 2, "", []siteName{
			{"val", "Number in a text.", "manual", "Documented", "/reference/functions/val"},
			{"asc", "See `val`.", "", "Neither label", ""},
		}},
		{"Conditions / Loops", 2, "", []siteName{
			{"for_next", "", "page", "Documented", "/reference/control-flow"},
		}},
		{"Not in the List", 2, "No group.", []siteName{}},
		{"Private", 3, "", []siteName{
			{"ran", "Did run.", "run", "Observed in CALYPSO", "/reference/functions/ran"},
		}},
	}
	if !reflect.DeepEqual(got.Groups, want) {
		t.Errorf("groups = %+v\nwant %+v", got.Groups, want)
	}
}

// Text below the names of a group would be missing from the site.
func TestReadGroupsTextBelowTheNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "functions.md")
	if err := os.WriteFile(path, []byte("## String Handling\n\n"+header+row("asc")+"\nMore text.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readGroups(path); err == nil || !strings.Contains(err.Error(), `"String Handling" has text below its names: "More text."`) {
		t.Errorf("err = %v, want it to name the group and the text", err)
	}
}

func TestCheckFunctionFiles(t *testing.T) {
	functions, err := vocabulary.ParseFunctions(strings.Replace(functionsPage, "| `inStr` |", "| [`inStr`](functions/inStr.md) |", 1))
	if err != nil {
		t.Fatal(err)
	}
	const good = "# inStr\n\n## Example\n\n```pcm\n# no heading\n```\n\n## Behavior\n\nText.\n"
	tests := []struct {
		name, file, content, want string
	}{
		{"both parts", "inStr.md", good, ""},
		{"CRLF line ends", "inStr.md", strings.ReplaceAll(good, "\n", "\r\n"), ""},
		{"behavior alone, with a smaller heading", "inStr.md", "# inStr\n\n## Behavior\n\n### More\n", ""},
		{"no such function", "inString.md", "# inString\n\n## Example\n", `no function "inString"`},
		{"another casing", "instr.md", "# instr\n\n## Example\n", `no function "instr"`},
		{"a function without evidence", "unknownOne.md", "# unknownOne\n\n## Example\n", `"unknownOne" has no page`},
		{"a word operator", "not.md", "# not\n\n## Example\n", `"not" has no page`},
		{"not Markdown", "inStr.txt", good, "want <function>.md"},
		{"another title", "inStr.md", "# instr\n\n## Example\n", `must start with "# inStr"`},
		{"text before the first part", "inStr.md", "# inStr\n\nText.\n\n## Example\n", "only the parts"},
		{"the wrong order", "inStr.md", "# inStr\n\n## Behavior\n\n## Example\n", "in this order"},
		{"another part", "inStr.md", "# inStr\n\n## Notes\n", "only the parts"},
		{"no part", "inStr.md", "# inStr\n", "has no part"},
	}
	for _, tt := range tests {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		err := checkFunctionFiles(dir, functions)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}

// A file and the link to it from the functions page need each other.
func TestCheckFunctionFilesLinks(t *testing.T) {
	const link = "[`inStr`](functions/inStr.md)"
	tests := []struct {
		name, cell string
		file       bool
		want       string
	}{
		{"neither", "`inStr`", false, ""},
		{"both", link, true, ""},
		{"a file without a link", "`inStr`", true, "write the name as [`inStr`](functions/inStr.md)"},
		{"a link without a file", link, false, `"inStr" links to a file that does not exist`},
	}
	for _, tt := range tests {
		functions, err := vocabulary.ParseFunctions(strings.Replace(functionsPage, "`inStr` |", tt.cell+" |", 1))
		if err != nil {
			t.Fatal(err)
		}
		dirs := map[string]string{"in a folder": t.TempDir()}
		if tt.file {
			if err := os.WriteFile(filepath.Join(dirs["in a folder"], "inStr.md"), []byte("# inStr\n\n## Example\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			dirs["without a folder"] = filepath.Join(t.TempDir(), "none")
		}
		for where, dir := range dirs {
			err := checkFunctionFiles(dir, functions)
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("%s, %s: err = %v, want %q", tt.name, where, err, tt.want)
			}
		}
	}
}

// Each function gets the sections of the Reference that call it or name it.
// The pointer from a topic page to the function's own file is no use of it, and
// neither is an attribute of the same name.
func TestReadMore(t *testing.T) {
	page := topicPage{path: "docs/reference/topics.md", content: strings.ReplaceAll(strings.Join([]string{
		"# Topics", "", "Text about `inStr`.", "",
		"## Calls with `for`", "", "A call: `1+inStr(\"a\",\"b\")`. Again `inStr`.", "",
		"## Other names", "", "`inStrX(1)`, `myinStr(1)`, `INSTR(1)`, inStr(1) as plain text, `a.inStr(1)`, `inStr = 1`.", "",
		"## Same", "", "See [`inStr`](functions/inStr.md).", "",
		"### Same", "", "[`inStr(1,2)`](functions/inStr.md) gave 0.", "",
		"## Code", "", "```pcm", "a = inStr(b, c)", "```", "",
		"## Table", "", "| `ran`, `inStr` | Text. |", "",
		"## Attributes", "", "| `len` | `ran` |", "",
		"## A call with an attribute's name", "", "`len(1)`",
	}, "\n"), "\n", "\r\n")}
	got := readMore([]topicPage{page}, []string{"inStr", "ran", "len", "unused"}, []vocabulary.Attribute{{Name: "len"}})
	link := func(anchor, section string) siteSection {
		return siteSection{Page: "docs/reference/topics.md", Anchor: anchor, Title: "Topics", Section: section}
	}
	want := map[string][]siteSection{
		"inStr": {link("", ""), link("calls-with-for", "Calls with `for`"), link("same-1", "Same"), link("code", "Code"), link("table", "Table")},
		"ran":   {link("table", "Table"), link("attributes", "Attributes")},
		"len":   {link("a-call-with-an-attributes-name", "A call with an attribute's name")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readMore = %+v\nwant %+v", got, want)
	}
}

// A new page of the Reference must get its place among the "Read more" links.
func TestReadTopicPages(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# Page\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range slices.Concat(topicPages, []string{"README.md", "builtins.md"}) {
		write(name)
	}
	got, err := readTopicPages(dir)
	if err != nil || len(got) != len(topicPages) || got[0].path != "docs/reference/"+topicPages[0] {
		t.Errorf("readTopicPages = %+v, %v", got, err)
	}
	write("new-topic.md")
	if _, err := readTopicPages(dir); err == nil || !strings.Contains(err.Error(), "new-topic.md") {
		t.Errorf("err = %v, want it to name new-topic.md", err)
	}
}

// Each class has its palette colour in both themes. The sample test of the
// site compares the colours that readers get.
func TestSiteThemes(t *testing.T) {
	palette := highlight.Palette{
		Background: highlight.Colours{Light: "#FFFFFF", Dark: "#1E1E1E"},
		Classes:    map[highlight.Class]highlight.Style{},
	}
	for _, class := range highlight.Classes() {
		palette.Classes[class] = highlight.Style{Colours: highlight.Colours{Light: "#000000", Dark: "#D4D4D4"}}
	}
	palette.Classes[highlight.UndocumentedFunction] = highlight.Style{
		Colours: highlight.Colours{Light: "#D00000", Dark: "#FF6464"}, Underline: true}
	content, err := renderSiteThemes(pages{palette: palette})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Themes []siteTheme }
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Themes) != 2 {
		t.Fatalf("%d themes, want 2", len(got.Themes))
	}
	for i, want := range []siteTheme{
		{Name: "pcm-light", Type: "light", Foreground: "#000000", Background: "#FFFFFF"},
		{Name: "pcm-dark", Type: "dark", Foreground: "#D4D4D4", Background: "#1E1E1E"},
	} {
		theme := got.Themes[i]
		if theme.Name != want.Name || theme.Type != want.Type || theme.Foreground != want.Foreground || theme.Background != want.Background {
			t.Errorf("theme %d = %+v, want %+v", i, theme, want)
		}
		colour := []string{"#D00000", "#FF6464"}[i]
		if !slices.Contains(theme.Settings, siteThemeRule{"support.function.undocumented.pcm", siteThemeStyle{colour, "underline"}}) {
			t.Errorf("%s: no rule gives undocumented functions %s, underlined", theme.Name, colour)
		}
	}
}
