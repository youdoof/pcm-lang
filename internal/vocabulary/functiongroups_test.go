package vocabulary

import (
	"reflect"
	"strings"
	"testing"
)

const groupsPage = `# Function groups

What this page is for.

## Foo Functions

<sub>In the manual: “Foo”</sub>

They make [foo](foo.md#bar).

- Make foo
- Break foo

## Other Names

These have groups of their own.

### Bar Names

### Baz Names

- Make foo
`

var groupsWant = FunctionGroups{Path: "function-groups.md", Groups: []FunctionGroup{
	{Name: Field{"Foo Functions", 5}, Level: 2, Text: "<sub>In the manual: “Foo”</sub>\n\nThey make [foo](foo.md#bar).",
		Tasks: []Field{{"Make foo", 11}, {"Break foo", 12}}},
	{Name: Field{"Other Names", 14}, Level: 2, Text: "These have groups of their own."},
	{Name: Field{"Bar Names", 18}, Level: 3},
	{Name: Field{"Baz Names", 20}, Level: 3, Tasks: []Field{{"Make foo", 22}}},
}}

func TestParseFunctionGroups(t *testing.T) {
	for _, page := range []string{groupsPage, strings.ReplaceAll(groupsPage, "\n", "\r\n")} {
		got, err := ParseFunctionGroups("function-groups.md", page)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, groupsWant) {
			t.Errorf("ParseFunctionGroups = %+v\nwant %+v", got, groupsWant)
		}
	}
}

// The page can mark the end of its text above the groups as one that the docs
// site shows too.
func TestParseFunctionGroupsIntro(t *testing.T) {
	const above = "What this page is for.\n"
	page := strings.Replace(groupsPage, above, above+"\n<!-- The docs site shows the text from here to the first group. -->\n\nAbout [foo](foo.md).\n\n- One foo.\n- Two foos.\n", 1)
	for _, page := range []string{page, strings.ReplaceAll(page, "\n", "\r\n")} {
		got, err := ParseFunctionGroups("function-groups.md", page)
		if err != nil {
			t.Fatal(err)
		}
		if want := "About [foo](foo.md).\n\n- One foo.\n- Two foos."; got.Intro != want {
			t.Errorf("Intro = %q, want %q", got.Intro, want)
		}
		if len(got.Groups) != len(groupsWant.Groups) {
			t.Errorf("Groups = %+v", got.Groups)
		}
	}
}

func TestParseFunctionGroupsRejects(t *testing.T) {
	for _, tt := range []struct{ name, old, new, want string }{
		{"no group", groupsPage, "# Function groups\n", "line 1: the page has no group, a heading that starts with ##"},
		{"a smaller group without a larger one", "## Foo", "### Foo", "line 5: a ### heading needs a ## heading above it"},
		{"a heading that is no group", "### Baz", "#### Baz", "line 20: a group has a heading with ## or ###"},
		{"a second title", "### Baz", "# Baz", "line 20: a group has a heading with ## or ###"},
		{"a group given twice", "Baz Names", "Foo Functions", `line 20: the group "Foo Functions" is there twice`},
		{"a task given twice", "- Break foo", "- Make foo", `line 12: the group "Foo Functions" has the task "Make foo" twice`},
		{"text below the tasks", "- Break foo", "Break foo", `line 12: the group "Foo Functions" has text below its tasks`},
		{"an empty task", "- Break foo", "- ", "line 12: the task has no name"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseFunctionGroups("function-groups.md", strings.Replace(groupsPage, tt.old, tt.new, 1))
			if want := "function-groups.md: " + tt.want; err == nil || err.Error() != want {
				t.Errorf("err = %v\nwant  %s", err, want)
			}
		})
	}
}
