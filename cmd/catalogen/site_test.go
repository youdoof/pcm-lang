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

// The site gets every function that has a file, with what the file says. Any
// other name has no page, a function that ran included.
func TestSiteFunctions(t *testing.T) {
	functions := []vocabulary.Function{
		{Name: "inStr", Group: "String Handling", Kind: vocabulary.BuiltInFunction, OwnFile: true,
			Calls: []string{"inStr([startIndex], text, search)", "inStr(text, search)"}, Description: "Position of a match.",
			Citation: "“A section” (p. 1-65)", Status: vocabulary.Observed, Notes: "A [note](expressions.md#x)."},
		{Name: "not", Kind: vocabulary.WordOperator, Status: vocabulary.Observed},
		{Name: "ran", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.Observed, Description: "Did run."},
		{Name: "pack", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.NeitherLabel, OwnFile: true},
		{Name: "unknownOne", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.NeitherLabel},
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
		"citation":    "“A section” (p. 1-65)",
		"status":      "Observed in CALYPSO",
		"notes":       "A [note](expressions.md#x).",
	} {
		if inStr[key] != want {
			t.Errorf("%s = %v, want %q", key, inStr[key], want)
		}
	}
	if calls, ok := got.Functions[1]["calls"].([]any); !ok || len(calls) != 0 {
		t.Errorf("calls of a function without a card = %v, want an empty list", got.Functions[1]["calls"])
	}
	calls, _ := inStr["calls"].([]any)
	if !slices.Equal(calls, []any{"inStr([startIndex], text, search)", "inStr(text, search)"}) {
		t.Errorf("calls = %v", inStr["calls"])
	}
}

// The list of all functions gets every name, below its group and in the order of
// the pages: a function with a file with its description, any other name with its
// notes. The names that are in no group come last, below the headings of their page.
func TestSiteGroups(t *testing.T) {
	windows := map[string]string{}
	for name, content := range docs {
		windows[name] = strings.ReplaceAll(content, "\n", "\r\n")
	}
	p, err := readPages(writeDocs(t, windows), nil, unfinished)
	if err != nil {
		t.Fatal(err)
	}
	content, err := renderSiteFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	type group struct { // TestSiteTasks checks the rest
		Name  string
		Level int
		Text  string
		Names []siteName
	}
	var got struct {
		Intro  string `json:"groups_intro"`
		Groups []group
	}
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	want := []group{
		{"String Handling", 2, "These cut *Strings*, see the [keywords](keywords.md).", []siteName{
			{"Big", "Does it.", "manual", "Documented", "/reference/functions/Big"},
			{"asc", "Does it.", "manual", "Documented", "/reference/functions/asc"},
			{"val", "Does it.", "manual", "Documented", "/reference/functions/val"},
		}},
		{"Undocumented functions", 2, "", []siteName{
			{"pack", "", "", "Neither label", "/reference/functions/pack"},
			{"unknownOne", "See `val`.", "", "Neither label", ""},
			{"lost", "", "", "Neither label", ""},
			{"ran", "It ran once.", "run", "Observed in CALYPSO", ""},
		}},
		{"Word operators", 2, "", []siteName{
			{"or", "", "page", "Observed in CALYPSO", "/reference/core-syntax#operator-precedence-and-parentheses"},
			{"not", "A note.", "page", "Observed in CALYPSO", "/reference/core-syntax#operator-precedence-and-parentheses"},
		}},
		{"Block names", 2, "", []siteName{
			{"for_next", "", "page", "Documented", "/reference/control-flow"},
		}},
	}
	if got.Intro != "An introduction." {
		t.Errorf("groups_intro = %q", got.Intro)
	}
	if !reflect.DeepEqual(got.Groups, want) {
		t.Errorf("groups = %+v\nwant %+v", got.Groups, want)
	}
}

// The list says where a text comes from. A name that nobody tested has nothing
// behind it, under the new label and the old one.
func TestSiteDescriptionFrom(t *testing.T) {
	undocumented := func(status vocabulary.Status, ownFile bool) vocabulary.Function {
		return vocabulary.Function{Name: "foo", Kind: vocabulary.UndocumentedFunction, Status: status, OwnFile: ownFile}
	}
	for _, tt := range []struct {
		function vocabulary.Function
		want     string
	}{
		{undocumented(vocabulary.Observed, true), "run"},
		{undocumented(vocabulary.KnownFromUse, true), "use"},
		{undocumented(vocabulary.Observed, false), "run"},
		{undocumented(vocabulary.KnownFromUse, false), "use"},
		{undocumented(vocabulary.NotTested, false), ""},
		{undocumented(vocabulary.NotTested, true), ""},
		{undocumented(vocabulary.NeitherLabel, true), ""},
		{undocumented(vocabulary.NeitherLabel, false), ""},
	} {
		content, err := renderSiteFunctions(pages{groups: []functionGroup{{functions: []vocabulary.Function{tt.function}}}})
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ Groups []siteGroup }
		if err := json.Unmarshal(content, &got); err != nil {
			t.Fatal(err)
		}
		if name := got.Groups[0].Names[0]; name.From != tt.want || name.Status != tt.function.Status {
			t.Errorf("%q, own file %t: %+v, want from %q", tt.function.Status, tt.function.OwnFile, name, tt.want)
		}
	}
}

// The site shows the text below the block of a function file, so only the parts
// it knows may stand there.
func TestCheckParts(t *testing.T) {
	const good = "\n## Example\n\n```pcm\n# no heading\n```\n\n## Behavior\n\nText.\n"
	tests := []struct {
		name, body, want string
	}{
		{"nothing", "", ""},
		{"an empty line", "\n", ""},
		{"both parts", good, ""},
		{"CRLF line ends", strings.ReplaceAll(good, "\n", "\r\n"), ""},
		{"behavior alone, with a smaller heading", "\n## Behavior\n\n### More\n", ""},
		{"a title", "\n# asc\n\n## Example\n", `line 13: "# asc": the text holds only the parts`},
		{"text before the first part", "\nText.\n\n## Example\n", `line 13: "Text.": the text holds only the parts`},
		{"the wrong order", "\n## Behavior\n\n## Example\n", `line 15: "## Example": each part stands once, in this order`},
		{"a part twice", "\n## Example\n\n## Example\n", `line 15: "## Example": each part stands once, in this order`},
		{"another part", "\n## Notes\n", `line 13: "## Notes": the text holds only the parts`},
		{"a smaller heading before the first part", "\n### More\n", `line 13: "### More": the text holds only the parts`},
	}
	for _, tt := range tests {
		const file = "reference/functions/asc.md"
		_, err := readPages(writeDocs(t, map[string]string{file: docs[file] + tt.body}), nil, unfinished)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(filepath.ToSlash(err.Error()), file+": "+tt.want)) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}

// Each function gets the sections of the Reference that call it or name it.
// The pointer from a topic page to the function's own file is no use of it, and
// neither is an attribute of the same name. The attributes that the manual lacks
// stand with their dot, so they hide no function.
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
	got := readMore([]topicPage{page}, []string{"inStr", "ran", "len", "unused"}, []vocabulary.Attribute{{Name: "len"}, {Name: "ran", Values: "Strings"}})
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
	}), []string{"val"}, append([]string{"ask"}, unfinished...))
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
		{"Word operators", "", []task{}},
		{"Block names", "", []task{}},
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
