package vocabulary

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// docs is a made-up docs folder that passes with every exemption gone, by the
// path of each file in it. deleteFile is a function that needs a warning.
var docs = map[string]string{
	"reference/function-groups.md": `# Function groups

## Files

Text about files.

- Remove files
- Read files

## Undocumented functions

## CAD
`,
	"reference/other-names.md": `# Names without a page

## Undocumented functions

| Name | Description | Evidence status | Notes |
| --- | --- | --- | --- |
| ` + "`cutFile`" + ` | Cuts. | Observed in CALYPSO | It ran. |
| ` + "`zipFile`" + ` | — | — | — |

## DMIS names

| Name | Callable | Notes |
| --- | --- | --- |
| ` + "`error`" + ` | DMIS preprocessor only | — |
| ` + "`P1`" + ` | DMIS preprocessor only | — |

## Word operators

| Name | Evidence status | Callable | Notes |
| --- | --- | --- | --- |
| ` + "`and`" + ` | Observed in CALYPSO | no | — |
`,
	"reference/functions/deleteFile.md": `---
name: deleteFile
group: Files
task: Remove files
description: Deletes a file.
calls:
  - deleteFile(fileName)
arguments:
  - name: fileName
    type: String
    text: The file.
labels: [Documented]
manual: p. 1-71
warning: This deletes a file for good.
---

## Example

Never run deleteFile(foo) for fun.

` + "```pcm" + `
foo = "deleteFile(foo)"
// deleteFile(foo)
bar = 1 // then deleteFile(foo)
xdeleteFile(foo)
` + "```" + `
`,
	"reference/functions/readFile.md": `---
name: readFile
group: Files
task: Read files
description: Reads a file.
calls:
  - readFile()
returns:
  type: String
  text: What the file holds.
labels: [Observed in CALYPSO, Documented]
manual: p. 1-72
---
`,
	"evidence/functions/readFile.md": "# readFile\n",
}

var docsKeywords = Keywords{
	Words:     []Word{{Text: "if"}},
	Operators: []Operator{{Text: "+", Group: Arithmetic}, {Text: "and", Group: Logical}},
	Values:    []Value{{Text: "pi"}},
}

// docsWarned are the functions of docs that need a warning.
var docsWarned = []string{"deleteFile"}

// change is the replacement of old by new in one file of docs. Without old, new
// is the whole file; without either, the file goes.
type change struct{ file, old, new string }

// writeDocs writes docs with some changes to a folder of its own.
func writeDocs(t *testing.T, changes ...change) string {
	t.Helper()
	files := maps.Clone(docs)
	for _, c := range changes {
		switch {
		case c.old != "":
			if !strings.Contains(files[c.file], c.old) {
				t.Fatalf("%s lost %q", c.file, c.old)
			}
			files[c.file] = strings.Replace(files[c.file], c.old, c.new, 1)
		case c.new != "":
			files[c.file] = c.new
		default:
			delete(files, c.file)
		}
	}
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// readError returns the error of reading docs, with slash paths from the docs
// folder.
func readError(t *testing.T, exemptions Exemptions, changes ...change) string {
	t.Helper()
	root := writeDocs(t, changes...)
	_, err := ReadFunctionSet(root, docsKeywords, docsWarned, exemptions)
	if err == nil {
		return ""
	}
	return filepath.ToSlash(strings.ReplaceAll(err.Error(), root+string(filepath.Separator), ""))
}

func TestReadFunctionSet(t *testing.T) {
	set, err := ReadFunctionSet(writeDocs(t), docsKeywords, docsWarned, nil)
	if err != nil {
		t.Fatal(err)
	}
	var files, others, groups []string
	for _, f := range set.Files {
		files = append(files, f.Name.Text)
	}
	for _, name := range set.Others.Names {
		others = append(others, name.Name.Text)
	}
	for _, g := range set.Groups.Groups {
		groups = append(groups, g.Name.Text)
	}
	for _, tt := range []struct{ got, want []string }{
		{files, []string{"deleteFile", "readFile"}},
		{others, []string{"cutFile", "zipFile", "error", "P1", "and"}},
		{groups, []string{"Files", "Undocumented functions", "CAD"}},
	} {
		if !slices.Equal(tt.got, tt.want) {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}

func TestReadFunctionSetRejects(t *testing.T) {
	const (
		groups = "reference/function-groups.md"
		others = "reference/other-names.md"
		remove = "reference/functions/deleteFile.md"
		read   = "reference/functions/readFile.md"
		word   = "reference/functions/if.md"
	)
	// named returns the change that adds a function file with a name.
	named := func(name string) change {
		return change{"reference/functions/" + name + ".md", "", strings.NewReplacer("readFile", name, "Observed in CALYPSO, ", "").Replace(docs[read])}
	}
	for _, tt := range []struct {
		name    string
		changes []change
		want    string
	}{
		{"an unknown group", []change{{read, "group: Files", "group: Foo"}}, read + `: line 3: function-groups.md has no group "Foo"`},
		{"an undocumented function in a group of the manual's functions", []change{{read, "labels: [Observed in CALYPSO, Documented]\nmanual: p. 1-72", "labels: [Observed in CALYPSO]"}}, read + `: line 3: the manual does not document "readFile", so its group is "Undocumented functions"`},
		{"a documented function in the group of the others", []change{{read, "group: Files\ntask: Read files", "group: Undocumented functions"}, {groups, "- Read files\n", ""}}, read + `: line 3: the manual documents "readFile", so its group is not "Undocumented functions"`},
		{"an unknown task", []change{{read, "task: Read files", "task: Foo"}}, read + `: line 4: the group "Files" has no task "Foo" in function-groups.md`},
		{"a task of another group", []change{{groups, "## CAD\n", "## CAD\n\n- Foo\n"}, {read, "task: Read files", "task: Foo"}}, read + `: line 4: the group "Files" has no task "Foo" in function-groups.md`},
		{"a task without functions", []change{{groups, "- Read files", "- Read files\n- Copy files"}}, groups + `: line 9: no function has the task "Copy files" of the group "Files"`},
		{"a task that only another group uses", []change{{groups, "## CAD\n", "## CAD\n\n- Read files\n"}}, groups + `: line 14: no function has the task "Read files" of the group "CAD"`},

		{"a function that is also an other name", []change{{others, "`zipFile`", "`readFile`"}}, others + `: line 8: "readFile" has a file of its own, readFile.md, so it cannot stand here too`},
		{"an other name given twice", []change{{others, "`P1`", "`zipFile`"}}, others + `: line 15: "zipFile" is there twice, first on line 8`},
		{"a function that is a statement word", []change{named("if")}, word + `: line 2: "if" is also in keywords.md`},
		{"a function that is a built-in value", []change{named("pi")}, `reference/functions/pi.md: line 2: "pi" is also in keywords.md`},
		{"a function that is an operator", []change{named("and"), {others, "`and`", "`or`"}}, `reference/functions/and.md: line 2: "and" is also in keywords.md`},
		{"an other name that is a statement word", []change{{others, "`zipFile`", "`if`"}}, others + `: line 8: "if" is also in keywords.md`},
		{"a word operator that is a statement word", []change{{others, "`and`", "`if`"}}, others + `: line 21: "if" is also in keywords.md`},

		{"a warning on a harmless function", []change{{read, "manual: p. 1-72", "manual: p. 1-72\nwarning: Foo."}}, read + `: line 13: "readFile" is not one of the functions with a warning`},
		{"an example that calls a risky function", []change{{remove, "// deleteFile(foo)", "deleteFile(foo)"}}, remove + ": line 23: the example calls deleteFile: write // in front, because the function needs a warning"},
		{"such a call inside another", []change{{remove, "xdeleteFile(foo)", `bar = inStr("a", deleteFile (foo))`}}, remove + ": line 25: the example calls deleteFile: write // in front, because the function needs a warning"},
		{"such a call in a block with CR LF", []change{{remove, "", strings.ReplaceAll(strings.Replace(docs[remove], "// deleteFile(foo)", "deleteFile(foo)", 1), "\n", "\r\n")}}, remove + ": line 23: the example calls deleteFile: write // in front, because the function needs a warning"},

		{"a malformed function file", []change{{read, "name: readFile", "name: foo"}}, read + `: line 2: the name "foo" is not the file's name, "readFile"`},
		{"malformed groups", []change{{groups, "", "# Foo\n"}}, groups + ": line 1: the page has no group, a heading that starts with ##"},
		{"malformed other names", []change{{others, "Cuts.", "Cuts"}}, others + `: line 7: Description: want one sentence or —, got "Cuts"`},
		{"a file that is no page", []change{{"reference/functions/foo.txt", "", "foo"}}, "reference/functions/foo.txt: want <function>.md"},
		{"a folder", []change{{"reference/functions/foo.md/bar.md", "", "foo"}}, "reference/functions/foo.md: want <function>.md"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := readError(t, nil, tt.changes...); got != tt.want {
				t.Errorf("err = %s\nwant  %s", got, tt.want)
			}
		})
	}
}

// Every way to write a code block in Markdown counts as an example, and prose
// does not.
func TestExampleCalls(t *testing.T) {
	const remove = "reference/functions/deleteFile.md"
	block, _, _ := strings.Cut(docs[remove], "## Example")
	above := strings.Count(block, "\n")
	for _, tt := range []struct {
		name string
		body []string
		line int // of the body, with the call that is refused; 0 for none
	}{
		{"a fence in a quotation", []string{"> ```pcm", "> deleteFile(foo)", "> ```"}, 2},
		{"a block below a quotation that leaves its fence open", []string{"> ```pcm", "> bar = 1", "", "```", "deleteFile(foo)", "```"}, 5},
		{"prose below a quotation that leaves its fence open", []string{"> ```pcm", "> bar = 1", "", "Use deleteFile(foo)."}, 0},
		{"a block indented by four spaces", []string{"Foo:", "", "    bar = 1", "    deleteFile(foo)"}, 4},
		{"a block indented by a tab", []string{"Foo:", "", "\tdeleteFile(foo)"}, 3},
		{"an indented block below a heading", []string{"## Example", "    deleteFile(foo)"}, 2},
		{"an indented block in a quotation", []string{"Foo:", ">     deleteFile(foo)"}, 2},
		{"an indented comment", []string{"Foo:", "", "    // deleteFile(foo)"}, 0},
		{"an indented line of a paragraph", []string{"Never use", "    deleteFile(foo) for fun."}, 0},
		{"a longer fence that holds a shorter one", []string{"````", "```", "deleteFile(foo)", "```", "````"}, 3},
		{"a block below such a fence", []string{"````", "```", "````", "", "```", "deleteFile(foo)", "```"}, 6},
		{"a fence that holds an indented one", []string{"```", "    ```", "deleteFile(foo)", "```"}, 3},
		{"a fence of tildes", []string{"~~~pcm", "deleteFile(foo)", "~~~"}, 2},
		{"a fence of tildes that holds one of backticks", []string{"~~~", "```", "deleteFile(foo)", "~~~"}, 3},
		{"a fence that holds one with a language", []string{"```", "```pcm", "deleteFile(foo)", "```"}, 3},
		{"a fence in a list item", []string{"- ```pcm", "  deleteFile(foo)", "  ```"}, 2},
		{"a fence in a numbered item", []string{"1. Foo:", "", "   ```pcm", "   deleteFile(foo)", "   ```"}, 4},
		{"a block below a list item that leaves its fence open", []string{"1. ```pcm", "   bar = 1", "", "```", "deleteFile(foo)", "```"}, 5},
		{"a fence in a quoted list item", []string{"> - ~~~", ">   deleteFile(foo)", ">   ~~~"}, 2},
		{"prose between and below fences", []string{"```", "bar = 1", "```", "Use deleteFile(foo).", "~~~", "bar = 1", "~~~", "- deleteFile(foo) works."}, 0},
		{"code in a line of prose", []string{"```deleteFile(foo)``` works.", "So deleteFile(foo) does."}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			want := ""
			if tt.line != 0 {
				want = fmt.Sprintf("%s: line %d: the example calls deleteFile: write // in front, because the function needs a warning", remove, above+tt.line)
			}
			for _, lineEnd := range []string{"\n", "\r\n"} {
				content := strings.ReplaceAll(block+strings.Join(tt.body, "\n")+"\n", "\n", lineEnd)
				if got := readError(t, nil, change{remove, "", content}); got != want {
					t.Errorf("with %q: err = %s\nwant %s", lineEnd, got, want)
				}
			}
		})
	}
}

func TestReadFunctionSetMissingFiles(t *testing.T) {
	for _, file := range []string{"reference/function-groups.md", "reference/other-names.md"} {
		_, err := ReadFunctionSet(writeDocs(t, change{file: file}), docsKeywords, docsWarned, nil)
		if !os.IsNotExist(err) {
			t.Errorf("without %s: err = %v", file, err)
		}
	}
	root := writeDocs(t)
	if err := os.RemoveAll(filepath.Join(root, "reference", "functions")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFunctionSet(root, docsKeywords, docsWarned, nil); !os.IsNotExist(err) {
		t.Errorf("without function files: err = %v, want %v", err, fs.ErrNotExist)
	}
}

// Each check that is off until the rewrite ends works when it is on: for all
// files, or for one.
func TestExemptions(t *testing.T) {
	const (
		foo    = "reference/functions/foo.md"
		remove = "reference/functions/deleteFile.md"
		read   = "reference/functions/readFile.md"
	)
	tests := []struct {
		exemption Exemption
		name      string
		change    change
		function  string
		want      string
	}{
		{MissingCard, "a card", change{foo, "", "---\nname: foo\ngroup: Undocumented functions\ntask: Foo\n---\n"}, "foo", foo + ": line 2: the file does not say how to call the function: description, calls and labels are missing"},
		{MissingTypes, "an argument's type", change{remove, "    type: String\n", ""}, "deleteFile", remove + `: line 9: the argument "fileName" has no type`},
		{MissingTypes, "the type of the result", change{read, "  type: String\n", ""}, "readFile", read + ": line 8: returns has no type"},
		{MissingTexts, "an argument's text", change{remove, "    text: The file.\n", ""}, "deleteFile", remove + `: line 9: the argument "fileName" has no text`},
		{MissingTask, "a task", change{read, "task: Read files", "description: Reads."}, "readFile", read + ": line 2: the field task is missing"},
		{MissingWarning, "a warning", change{remove, "warning: This deletes a file for good.\n", ""}, "deleteFile", remove + ": line 2: \"deleteFile\" needs a warning"},
		{MissingEvidence, "an evidence file", change{file: "evidence/functions/readFile.md"}, "readFile", read + ": line 11: the label Observed in CALYPSO needs the evidence file docs/evidence/functions/readFile.md"},
		{OldNotes, "old notes", change{read, "manual: p. 1-72", "manual: p. 1-72\nold_notes: Foo."}, "readFile", read + ": line 13: old_notes is allowed only until the page is rewritten"},
		{OldCitation, "an old citation", change{read, "manual: p. 1-72", "manual: p. 1-72\nold_citation: “Foo” (p. 1-72)"}, "readFile", read + ": line 13: old_citation is allowed only until the page is rewritten"},
	}
	seen := map[Exemption]bool{}
	for _, tt := range tests {
		seen[tt.exemption] = true
		t.Run(tt.name, func(t *testing.T) {
			changes := []change{tt.change}
			if tt.exemption == MissingTask {
				// The second description goes, and so does the task without functions.
				changes = append(changes, change{read, "\ndescription: Reads a file.", ""}, change{"reference/function-groups.md", "- Read files\n", ""})
			}
			if tt.exemption == MissingCard {
				changes = append(changes, change{"reference/function-groups.md", "## Undocumented functions\n", "## Undocumented functions\n\n- Foo\n"})
			}
			if got := readError(t, nil, changes...); got != tt.want {
				t.Errorf("on for all files: err = %s\nwant %s", got, tt.want)
			}
			if got := readError(t, Exemptions{tt.exemption: {tt.function}}, changes...); got != tt.want {
				t.Errorf("on for this file: err = %s\nwant %s", got, tt.want)
			}
			other := "readFile"
			if tt.function == other {
				other = "deleteFile"
			}
			for _, off := range []Exemptions{{tt.exemption: nil}, {tt.exemption: {other}}} {
				if got := readError(t, off, changes...); got != "" {
					t.Errorf("off for this file: err = %s", got)
				}
			}
		})
	}
	for exemption := range UntilTheRewriteEnds {
		if !seen[exemption] {
			t.Errorf("no test switches on the check behind %q", exemption)
		}
	}
	if got, want := readError(t, Exemptions{MissingTask: {"foo"}}), `the exemption "missing task" names "foo", which has no function file`; got != want {
		t.Errorf("err = %s, want %s", got, want)
	}
}

// A misspelled name among the functions with a warning would leave a risky one
// without it. A name without a page is no mistake: it gets its page later.
func TestReadFunctionSetWarned(t *testing.T) {
	root := writeDocs(t)
	if _, err := ReadFunctionSet(root, docsKeywords, []string{"deleteFile", "zipFile"}, nil); err != nil {
		t.Error(err)
	}
	_, err := ReadFunctionSet(root, docsKeywords, []string{"deleteFile", "zipfile"}, nil)
	if want := `the list of functions with a warning names "zipfile", which has no function file and is not in other-names.md`; err == nil || err.Error() != want {
		t.Errorf("err = %v\nwant  %s", err, want)
	}
}

// Functions gives the generator the names in the order of the groups. Within a
// group the functions with a file stand in their place by name, and the other
// names keep the order of their page. The names that are no undocumented
// functions come last, under the headings of their page.
func TestFunctionSetFunctions(t *testing.T) {
	root := writeDocs(t,
		change{"reference/functions/deleteFile.md", "manual: p. 1-71", "manual: p. 1-71\nold_notes: A note.\nold_citation: “Files” (p. 1-71)"},
		change{"reference/functions/moveFile.md", "", strings.NewReplacer("readFile", "moveFile", "manual: p. 1-72\n", "", "group: Files\ntask: Read files", "group: Undocumented functions\ntask: Foo",
			"[Observed in CALYPSO, Documented]", "[Known from use]").Replace(docs["reference/functions/readFile.md"])},
		change{"reference/functions/packFile.md", "", "---\nname: packFile\ngroup: Undocumented functions\ntask: Foo\n---\n"},
		change{"reference/function-groups.md", "## Undocumented functions\n", "## Undocumented functions\n\n- Foo\n"})
	set, err := ReadFunctionSet(root, docsKeywords, docsWarned, UntilTheRewriteEnds)
	if err != nil {
		t.Fatal(err)
	}
	const undocumented = "Undocumented functions"
	want := []Function{
		{Group: "Files", Task: "Remove files", Name: "deleteFile", Kind: BuiltInFunction, Calls: []string{"deleteFile(fileName)"}, Description: "Deletes a file.",
			Citation: "“Files” (p. 1-71)", Status: Documented, Warning: "This deletes a file for good.", Notes: "A note.", OwnFile: true},
		{Group: "Files", Task: "Read files", Name: "readFile", Kind: BuiltInFunction, Calls: []string{"readFile()"}, Description: "Reads a file.",
			Citation: "p. 1-72", Status: Observed, OwnFile: true},
		{Group: undocumented, Name: "cutFile", Kind: UndocumentedFunction, Description: "Cuts.", Status: Observed, Notes: "It ran."},
		{Group: undocumented, Task: "Foo", Name: "moveFile", Kind: UndocumentedFunction, Calls: []string{"moveFile()"}, Description: "Reads a file.",
			Status: KnownFromUse, OwnFile: true},
		{Group: undocumented, Task: "Foo", Name: "packFile", Kind: UndocumentedFunction, Status: NeitherLabel, OwnFile: true},
		{Group: undocumented, Name: "zipFile", Kind: UndocumentedFunction, Status: NeitherLabel},
		{Group: "DMIS names", Name: "error", Kind: PreprocessorName, Status: NeitherLabel, Outside: true},
		{Group: "DMIS names", Name: "P1", Kind: PreprocessorName, Status: NeitherLabel, Outside: true},
		{Group: "Word operators", Name: "and", Kind: WordOperator, Status: Observed, Outside: true},
	}
	if got := set.Functions(); !reflect.DeepEqual(got, want) {
		t.Errorf("Functions = %+v\nwant %+v", got, want)
	}
}
