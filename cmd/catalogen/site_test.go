package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// The site gets every function that has a file, with what the file says. Any
// other name has no page, a function that ran included.
func TestSiteFunctions(t *testing.T) {
	functions := []vocabulary.Function{
		{Name: "inStr", Group: "String Handling", Kind: vocabulary.BuiltInFunction, OwnFile: true,
			Calls: []string{"inStr([startIndex], text, search)", "inStr(text, search)"}, Description: "Position of a match."},
		{Name: "not", Kind: vocabulary.WordOperator},
		{Name: "ran", Kind: vocabulary.UndocumentedFunction, Description: "Did run."},
		{Name: "pack", Kind: vocabulary.UndocumentedFunction, OwnFile: true},
		{Name: "unknownOne", Kind: vocabulary.UndocumentedFunction},
	}
	content, err := renderSiteFunctions(pages{functions: functions})
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Functions []map[string]any }
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Functions) != 2 || got.Functions[0]["name"] != "inStr" || got.Functions[1]["name"] != "pack" {
		t.Fatalf("functions = %v, want inStr and pack", got.Functions)
	}
	inStr := got.Functions[0]
	for key, want := range map[string]string{
		"description": "Position of a match.",
		"group":       "String Handling",
	} {
		if inStr[key] != want {
			t.Errorf("%s = %v, want %q", key, inStr[key], want)
		}
	}
	calls, _ := inStr["calls"].([]any)
	if !slices.Equal(calls, []any{"inStr([startIndex], text, search)", "inStr(text, search)"}) {
		t.Errorf("calls = %v", inStr["calls"])
	}
}

// A function file reaches the site with every fact of its card, and with the path
// of its evidence file when there is one.
func TestSiteCard(t *testing.T) {
	const card = `---
name: ask
group: String Handling
task: Cut Strings
description: Asks.
calls:
  - ask(title, [item], ...)
arguments:
  - name: title
    type: String
    text: The *title*.
  - name: item
    type: unknown
    text: An item.
returns:
  type: String or Number
  text: The item.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-67
---

## Example

## Common mistake

## Notes
`
	p, err := readPages(writeDocs(t, map[string]string{
		"reference/functions/ask.md": card, "evidence/functions/ask.md": "# ask: evidence\n",
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Functions []map[string]any }
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	byName := map[string]map[string]any{}
	for _, f := range got.Functions {
		byName[f["name"].(string)] = f
	}
	value := func(name, kind, text string) map[string]any {
		return map[string]any{"name": name, "type": kind, "text": text}
	}
	for name, want := range map[string]map[string]any{
		"ask": {
			"arguments": []any{value("title", "String", "The *title*."), value("item", "unknown", "An item.")},
			"returns":   map[string]any{"type": "String or Number", "text": "The item."},
			"labels":    []any{"Documented", "Observed in CALYPSO"}, "manual": "p. 1-67", "evidence": "docs/evidence/functions/ask.md",
		},
		"val":  {"arguments": []any{}, "returns": nil, "labels": []any{"Documented"}, "manual": "p. 1-64", "evidence": ""},
		"pack": {"arguments": []any{}, "returns": nil, "labels": []any{"Known from use"}, "manual": "", "evidence": ""},
	} {
		for key, value := range want {
			if got, ok := byName[name][key]; !ok || !reflect.DeepEqual(got, value) {
				t.Errorf("%s: %s = %#v, want %#v", name, key, got, value)
			}
		}
	}
}

// Only inquireParameterList has arguments that repeat together.
func TestSiteRepeats(t *testing.T) {
	content, err := renderSiteFunctions(pages{functions: []vocabulary.Function{{Name: "one", OwnFile: true, Repeats: 2}}})
	if err != nil || !strings.Contains(string(content), `"repeats": 2`) {
		t.Errorf("functions.json has no repeats (%v): %s", err, content)
	}
}

// The site gets the groups in the order of their page. A name of a group without a
// file stands apart, a function that ran included. The names that are in no group
// are not on the site.
func TestSiteGroups(t *testing.T) {
	windows := map[string]string{}
	for name, content := range docs {
		windows[name] = strings.ReplaceAll(content, "\n", "\r\n")
	}
	p, err := readPages(writeDocs(t, windows), nil)
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	type group struct { // TestSiteTasks checks the rest
		Name  string
		Text  string
		Names []string `json:"names_without_page"`
	}
	var got struct {
		Intro  string `json:"groups_intro"`
		Groups []group
	}
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	want := []group{
		{"String Handling", "These cut *Strings*, see the [keywords](keywords.md).", []string{}},
		{"Undocumented functions", "", []string{"lost", "ran", "unknownOne"}},
	}
	if got.Intro != "An introduction." {
		t.Errorf("groups_intro = %q", got.Intro)
	}
	if !reflect.DeepEqual(got.Groups, want) {
		t.Errorf("groups = %+v\nwant %+v", got.Groups, want)
	}
}

// The site shows the text below the block of a function file, so only the parts
// it knows may stand there.
func TestCheckParts(t *testing.T) {
	const good = "\n## Example\n\n```pcm\n# no heading\n```\n\n## Common mistake\n\nText.\n\n## Notes\n\nText.\n"
	const only, once = ": the text holds only the parts", ": each part stands once, in this order"
	const file = "reference/functions/asc.md"
	for _, tt := range []struct {
		name, body string
		line       int
		text, why  string
	}{
		{name: "nothing"},
		{name: "an empty line", body: "\n"},
		{name: "all parts", body: good},
		{name: "CRLF line ends", body: strings.ReplaceAll(good, "\n", "\r\n")},
		{name: "notes alone, with a smaller heading", body: "\n## Notes\n\n### More\n"},
		{"a title", "\n# asc\n\n## Example\n", 12, "# asc", only},
		{"text before the first part", "\nText.\n\n## Example\n", 12, "Text.", only},
		{"the wrong order", "\n## Common mistake\n\n## Example\n", 14, "## Example", once},
		{"the wrong order at the end", "\n## Notes\n\n## Common mistake\n", 14, "## Common mistake", once},
		{"a part twice", "\n## Example\n\n## Example\n", 14, "## Example", once},
		{"another part", "\n## Remarks\n", 12, "## Remarks", only},
		{"the old part", "\n## Example\n\n## Behavior\n\nText.\n", 14, "## Behavior", only},
		{"a smaller heading before the first part", "\n### More\n", 12, "### More", only},
	} {
		_, err := readPages(writeDocs(t, map[string]string{file: docs[file] + tt.body}), nil)
		want := fmt.Sprintf("%s: line %d: %q%s", file, tt.line, tt.text, tt.why)
		if tt.text == "" && err != nil || tt.text != "" && (err == nil || !strings.Contains(filepath.ToSlash(err.Error()), want)) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, want)
		}
	}
}

// Each function gets the sections of the Reference that call it or name it.
// An attribute of the same name is no use of it. Nor is display in an example, where it
// only shows a result. The attributes that the manual lacks
// stand with their dot, so they hide no function.
func TestReadMore(t *testing.T) {
	page := topicPage{path: "docs/reference/topics.md", content: strings.ReplaceAll(strings.Join([]string{
		"# Topics", "", "Text about `inStr`.", "",
		"## Calls with `for`", "", "A call: `1+inStr(\"a\",\"b\")`. Again `inStr`.", "",
		"## Other names", "", "`inStrX(1)`, `myinStr(1)`, `INSTR(1)`, inStr(1) as plain text, `a.inStr(1)`, `inStr = 1`.", "",
		"## Same", "", "See [the function](functions/inStr.md).", "",
		"### Same", "", "[`inStr(1,2)`](functions/inStr.md) gave 0.", "",
		"## Code", "", "```pcm", "a = inStr(b, c)", "```", "",
		"## Table", "", "| `ran`, `inStr` | Text. |", "",
		"## Text with a link", "", "It takes [`inStr`](/docs/reference/functions/inStr.md) to do this.", "",
		"## Shown", "", "```pcm", "display(inStr(1))", "```", "",
		"## Display", "", "`display(1)`", "",
		"## Attributes", "", "| `len` | `ran` |", "",
		"## A call with an attribute's name", "", "`len(1)`",
	}, "\n"), "\n", "\r\n")}
	got := readMore([]topicPage{page}, []string{"inStr", "ran", "len", "display", "unused"}, []vocabulary.Attribute{{Name: "len"}, {Name: "ran", Values: "Strings"}})
	link := func(anchor, section string) siteSection {
		return siteSection{Page: "docs/reference/topics.md", Anchor: anchor, Title: "Topics", Section: section}
	}
	want := map[string][]siteSection{
		"inStr":   {link("", ""), link("calls-with-for", "Calls with `for`"), link("same-1", "Same"), link("code", "Code"), link("table", "Table"), link("text-with-a-link", "Text with a link"), link("shown", "Shown")},
		"display": {link("display", "Display")},
		"ran":     {link("table", "Table"), link("attributes", "Attributes")},
		"len":     {link("a-call-with-an-attributes-name", "A call with an attribute's name")},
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
	for _, name := range slices.Concat(topicPages, []string{"README.md", "function-groups.md", "other-names.md"}) {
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

// The site's side list shows each group's functions under their tasks, marks
// those with a warning, and leads to the overview of the group. The names of the
// group that have no page stand in no task.
func TestSiteTasks(t *testing.T) {
	p, err := readPages(writeDocs(t, map[string]string{
		"reference/function-groups.md": strings.Replace(docs["reference/function-groups.md"], "## Undocumented functions", "- Join Strings\n\n## Input / Output\n\n- Ask\n\n## Undocumented functions", 1),
		"reference/functions/asc.md":   strings.Replace(functionFile("asc"), "Cut Strings", "Join Strings", 1),
		"reference/functions/ask.md":   strings.NewReplacer("String Handling", "Input / Output", "Cut Strings", "Ask").Replace(functionFile("ask")),
		"reference/functions/val.md":   strings.Replace(functionFile("val"), "calls:", "warning: This makes a mess.\ncalls:", 1),
	}), []string{"val"})
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	type task struct {
		Name      string
		Functions []string
	}
	var got struct {
		Functions []struct{ Name, Task, Warning string }
		Groups    []struct {
			Name, Page string
			Tasks      []task
		}
	}
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	warnings := map[string]string{}
	tasks := map[string]string{}
	for _, f := range got.Functions {
		warnings[f.Name], tasks[f.Name] = f.Warning, f.Task
	}
	if warnings["val"] != "This makes a mess." || warnings["asc"] != "" {
		t.Errorf("warnings = %q", warnings)
	}
	if tasks["val"] != "Cut Strings" || tasks["asc"] != "Join Strings" || tasks["pack"] != "Pack files" {
		t.Errorf("tasks = %q", tasks)
	}
	want := []struct {
		name, page string
		tasks      []task
	}{
		{"String Handling", "/reference/functions/string-handling", []task{{"Cut Strings", []string{"Big", "val"}}, {"Join Strings", []string{"asc"}}}},
		{"Input / Output", "/reference/functions/input-output", []task{{"Ask", []string{"ask"}}}},
		{"Undocumented functions", "/reference/functions/undocumented-functions", []task{{"Pack files", []string{"pack"}}}},
	}
	if len(got.Groups) != len(want) {
		t.Fatalf("groups = %+v", got.Groups)
	}
	for i, w := range want {
		if g := got.Groups[i]; g.Name != w.name || g.Page != w.page || !reflect.DeepEqual(g.Tasks, w.tasks) {
			t.Errorf("group %d = %+v, want %+v", i, g, w)
		}
	}
}
