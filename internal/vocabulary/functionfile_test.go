package vocabulary

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fooFile is a made-up function file that holds every field but repeats.
const fooFile = `---
name: foo
group: Made-up Functions
task: Try things out
description: Joins two values.
calls:
  - foo(first, [second], ...)
  - foo(list).size
arguments:
  - name: first
    type: String, Number or Boolean
    text: "The value to start with: any."
  - name: second
    type: Number or String
    text: The value to add.
  - name: list
    type: unknown
    text: All values at once.
returns:
  type: String
  text: "` + "`\\\"\\\"`" + ` or a path such as C:\\foo."
labels: [Documented, Known from use]
manual: pp. 1-67–1-68
warning: This makes a mess.
old_notes: See [Bar](bar.md#baz) (p. 1-68).
old_citation: “Foo” (pp. 1-67–1-68)
---

## Example

Text: with # anything, and a line of
---
`

var fooWant = FunctionFile{
	Path:        "functions/foo.md",
	Name:        Field{"foo", 2},
	Group:       Field{"Made-up Functions", 3},
	Task:        Field{"Try things out", 4},
	Description: Field{"Joins two values.", 5},
	Calls:       []Field{{"foo(first, [second], ...)", 7}, {"foo(list).size", 8}},
	Arguments: []Argument{
		{Name: Field{"first", 10}, Type: Field{"String, Number or Boolean", 11}, Text: Field{"The value to start with: any.", 12}},
		{Name: Field{"second", 13}, Type: Field{"Number or String", 14}, Text: Field{"The value to add.", 15}},
		{Name: Field{"list", 16}, Type: Field{"unknown", 17}, Text: Field{"All values at once.", 18}},
	},
	Returns:     &Returns{Line: 19, Type: Field{"String", 20}, Text: Field{"`\"\"` or a path such as C:\\foo.", 21}},
	Labels:      []Label{LabelDocumented, LabelKnownFromUse},
	Manual:      Field{"pp. 1-67–1-68", 23},
	Warning:     Field{"This makes a mess.", 24},
	OldNotes:    Field{"See [Bar](bar.md#baz) (p. 1-68).", 25},
	OldCitation: Field{"“Foo” (pp. 1-67–1-68)", 26},
	Body:        "\n## Example\n\nText: with # anything, and a line of\n---\n",
	BodyLine:    28,

	ArgumentsLine: 9,
	LabelsLine:    22,
}

func TestParseFunctionFile(t *testing.T) {
	got, err := ParseFunctionFile("functions/foo.md", fooFile)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, fooWant) {
		t.Errorf("ParseFunctionFile = %+v, want %+v", got, fooWant)
	}
}

// A Windows checkout gives the file CR LF. The facts are the same, and the text
// below the block keeps its line ends.
func TestParseFunctionFileCRLF(t *testing.T) {
	got, err := ParseFunctionFile("functions/foo.md", strings.ReplaceAll(fooFile, "\n", "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := fooWant
	want.Body = "\r\n## Example\r\n\r\nText: with # anything, and a line of\r\n---\r\n"
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseFunctionFile = %+v, want %+v", got, want)
	}
}

// rejection is one change to fooFile and the whole error it must give, but for
// the path in front.
type rejection struct{ name, old, new, want string }

func checkRejections(t *testing.T, tests []rejection) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(fooFile, tt.old) {
				t.Fatalf("fooFile lost %q", tt.old)
			}
			content := strings.Replace(fooFile, tt.old, tt.new, 1)
			want := "functions/foo.md: " + tt.want
			for _, content := range []string{content, strings.ReplaceAll(content, "\n", "\r\n")} {
				if _, err := ParseFunctionFile("functions/foo.md", content); err == nil || err.Error() != want {
					t.Errorf("err = %v\nwant  %s", err, want)
				}
			}
		})
	}
}

func TestParseFunctionFileRejectsShapes(t *testing.T) {
	const description = "description: Joins two values."
	checkRejections(t, []rejection{
		{"an empty file", fooFile, "", "line 1: the file must start with a line that holds only ---"},
		{"no block", "---\nname", "name", "line 1: the file must start with a line that holds only ---"},
		{"a block that never ends", fooFile, "---\nname: foo\n", "line 1: the block needs a closing line that holds only ---"},
		{"an empty block", fooFile, "---\n---\n", "line 2: the field name is missing"},

		{"an empty line", "group:", "\ngroup:", `line 3: want "field: value", got ""`},
		{"a comment", "group:", "# foo\ngroup:", `line 3: want "field: value", got "# foo"`},
		{"no space behind the colon", "group: M", "group:M", `line 3: want "field: value", got "group:Made-up Functions"`},
		{"an indented first field", "name: foo", " name: foo", `line 2: want "field: value", got " name: foo"`},
		{"an unknown field", "group:", "grp:", `line 3: unknown field "grp"; want one of name, group, task, description, calls, arguments, repeats, returns, labels, manual, warning, old_notes, old_citation`},
		{"a repeated field", "task: Try", "group: Try", `line 4: the field group is there twice`},
		{"an unknown field of an argument", "    type: unknown", "    kind: unknown", `line 17: unknown field "kind"; want one of name, type, text`},
		{"a repeated field of an argument", "    type: unknown", "    name: unknown", "line 17: the field name is there twice"},
		{"an unknown field of returns", "  type: String\n  text: \"`", "  kind: String\n  text: \"`", `line 20: unknown field "kind"; want one of type, text`},

		{"an empty value", "task: Try things out", "task:", "line 4: task is empty: give it a value or leave the field out"},
		{"an empty value behind a space", "task: Try things out", "task: ", "line 4: task is empty: give it a value or leave the field out"},
		{"an empty value in quotes", "task: Try things out", `task: ""`, "line 4: task is empty: give it a value or leave the field out"},
		{"an empty type", "    type: unknown", "    type:", "line 17: type is empty: give it a value or leave the field out"},
		{"an empty list", "calls:\n  - foo(first, [second], ...)\n  - foo(list).size\n", "calls:\n", "line 6: calls is empty: give it a value or leave the field out"},
		{"an empty item", "  - foo(list).size", "  - ", "line 8: calls is empty: give it a value or leave the field out"},
		{"empty returns", "returns:\n  type: String\n  text: ", "returns:\nrepeats: ", "line 19: returns is empty: give it a value or leave the field out"},

		{"a value on two lines", description, description + "\n  And more.", "line 6: description: a value stands on one line"},
		{"a value below its field", description, "description:\n  Joins two values.", "line 6: description: a value stands on one line"},
		{"a folded value", description, "description: >-\n  Joins two values.", "line 6: description: a value stands on one line"},
		{"a call form on two lines", "[second], ...)", "[second],\n    ...)", "line 8: calls: a value stands on one line"},
		{"an argument's text on two lines", "The value to add.", "The value\n      to add.", "line 16: text: a value stands on one line"},

		{"a list on one line", "calls:\n", "calls: [foo()]\n", `line 6: calls: want a list, each item on a line of its own below it, as "  - item"`},
		{"a list with another indent", "  - foo(first", "- foo(first", `line 7: want "field: value", got "- foo(first, [second], ...)"`},
		{"a list indented too far", "  - foo(first", "    - foo(first", `line 7: calls: want an item as "  - item", got "    - foo(first, [second], ...)"`},
		{"an item without a space", "  - foo(list)", "  -foo(list)", `line 8: calls: want an item as "  - item", got "  -foo(list).size"`},
		{"an argument that is no group of fields", "  - name: first", "  - first", `line 10: want "field: value", got "first"`},
		{"an argument's field with another indent", "    type: unknown", "   type: unknown", `line 17: want "field: value" indented by 4 spaces, got "   type: unknown"`},
		{"returns on one line", "returns:\n", "returns: String\n", `line 19: returns: want its fields on lines of their own below it, as "  type: String"`},
		{"returns indented too far", "returns:\n  type", "returns:\n   type", `line 20: want "field: value" indented by 2 spaces, got "   type: String"`},
	})
}

// GitHub shows the block as YAML, so a value that YAML would read as something
// else must be in double quotes.
func TestParseFunctionFileRejectsValues(t *testing.T) {
	const old = "task: Try things out"
	tests := []rejection{
		{"a quote that never closes", old, `task: "Try`, `line 4: task: the value needs a double quote at its end, and none before it but as \"`},
		{"a lone quote", old, `task: "`, `line 4: task: the value needs a double quote at its end, and none before it but as \"`},
		{"a closing quote that is escaped", old, `task: "Try\"`, `line 4: task: the value needs a double quote at its end, and none before it but as \"`},
		{"text behind the closing quote", old, `task: "Try" it`, `line 4: task: the value needs a double quote at its end, and none before it but as \"`},
		{"a quote inside quotes", old, `task: "Try "it" out"`, `line 4: task: the value needs a double quote at its end, and none before it but as \"`},
		{"a backslash inside quotes", old, `task: "Try C:\foo"`, `line 4: task: write \\ for a backslash and \" for a double quote; no other \ may stand in double quotes`},
		{"a space in front", old, "task:  Try", "line 4: task: a space or tab stands before or after the value"},
		{"a space behind", old, "task: Try ", "line 4: task: a space or tab stands before or after the value"},
		{"a tab inside", old, "task: Try\tit", "line 4: '\\t' may not stand in the block"},
		{"a lone carriage return", old, "task: Try\rit", "line 4: '\\r' may not stand in the block"},
		{"a line end that only YAML knows", old, "task: Try\u2028it", "line 4: '\\u2028' may not stand in the block"},
		{"broken UTF-8", old, "task: Try\xff", "line 4: the line is not valid UTF-8"},
		{"an argument's text", "The value to add.", "`foo` is added.", "line 15: text: put the value in double quotes: YAML gives its first character a meaning"},
		{"a call form", "foo(list).size", "[foo]", "line 8: calls: put the value in double quotes: YAML gives its first character a meaning"},
	}
	for value, reason := range map[string]string{
		"Try: it":             `it holds ": "`,
		"Try:":                "it ends with a colon",
		"Try #it":             `it holds " #"`,
		"yes":                 "YAML reads it as something other than text",
		"Null":                "YAML reads it as something other than text",
		"~":                   "YAML reads it as something other than text",
		"12":                  "YAML reads it as something other than text",
		"5.":                  "YAML reads it as something other than text",
		"+1.5e3":              "YAML reads it as something other than text",
		"1:30":                "YAML reads it as something other than text",
		"0x1F":                "YAML reads it as something other than text",
		".inf":                "YAML reads it as something other than text",
		"2026-12-29":          "YAML reads it as something other than text",
		"2026-12-29 10:00:00": "YAML reads it as something other than text",
		"<<":                  "YAML reads it as something other than text",
		"=":                   "YAML reads it as something other than text",
	} {
		tests = append(tests, rejection{value, old, "task: " + value, "line 4: task: put the value in double quotes: " + reason})
	}
	for _, first := range "-?:,[]{}#&*!|>'%@`" {
		value := string(first) + "foo"
		tests = append(tests, rejection{value, old, "task: " + value,
			"line 4: task: put the value in double quotes: YAML gives its first character a meaning"})
	}
	checkRejections(t, tests)
}

// These need no quotes, and may have them.
func TestParseFunctionFileTakesValues(t *testing.T) {
	for _, value := range []string{
		"Numbers, Strings [and] {more}", "a:b", "a#b", "5 values", "12.5 mm", "1-2 of them", "No value", "It's 'here'",
		`Say "foo"`, `C:\foo`, "A **label**, **Observed in CALYPSO** – `foo`", "(foo)", ".foo", "…", "y",
	} {
		quoted := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
		for _, raw := range []string{value, quoted} {
			got, err := ParseFunctionFile("functions/foo.md", strings.Replace(fooFile, "Try things out", raw, 1))
			if err != nil {
				t.Errorf("%s: %v", raw, err)
			} else if got.Task.Text != value {
				t.Errorf("%s: Task = %q, want %q", raw, got.Task.Text, value)
			}
		}
	}
}

func TestParseFunctionFileRejectsRules(t *testing.T) {
	const (
		secondForm = "  - foo(list).size\n"
		labels     = "labels: [Documented, Known from use]"
		manual     = "manual: pp. 1-67–1-68\n"
		types      = "; want String, Number, Boolean, List, Point or Any, several joined as \"String or Number\", or unknown alone"
		oneOrTwo   = "line 22: labels: want one or two labels on this line, as [Documented] or [Documented, Observed in CALYPSO]"
	)
	checkRejections(t, []rejection{
		{"another name than the file's", "name: foo", "name: bar", `line 2: the name "bar" is not the file's name, "foo"`},
		{"no name", "name: foo\n", "", "line 26: the field name is missing"},
		{"no group", "group: Made-up Functions\n", "", "line 26: the field group is missing"},
		{"no description", "description: Joins two values.\n", "", "line 26: the field description is missing"},
		{"no call forms", "calls:\n  - foo(first, [second], ...)\n" + secondForm, "", "line 24: the field calls is missing"},
		{"no labels", labels + "\n", "", "line 26: the field labels is missing"},
		{"a description without a full stop", "two values.", "two values", "line 5: description: want a full stop at the end"},
		{"a warning that says so twice", "This makes a mess.", `"Warning: This makes a mess."`, "line 24: warning: leave out \"Warning:\", which the page adds"},

		{"a call of another function", secondForm, "  - bar()\n", "line 8: calls: `bar()` does not call `foo`"},
		{"a call form that never ends", secondForm, "  - foo(list\n", "line 8: calls: `foo(list` has no closing parenthesis"},
		{"a call form in another notation", secondForm, "  - foo(list[, size])\n", `line 8: calls: "list[" is not a parameter: want name or [name], in camelCase, separated by a comma and a space`},
		{"a call form that repeats nothing", secondForm, "  - foo(...)\n", "line 8: calls: `foo(...)`: ... repeats the parameter before it and comes last"},
		{"a call form with more behind it", secondForm, "  - foo(list)+1\n", "line 8: calls: `foo(list)+1` ends with \"+1\"; only an .attribute may follow the call"},
		{"a repeat before the last argument", secondForm, "  - foo(list, ..., last)\n", "line 8: calls: `foo(list, ..., last)`: ... repeats the parameter before it and comes last"},
		{"a call form without a space after a comma", secondForm, "  - foo(list,size)\n", `line 8: calls: "list,size" is not a parameter: want name or [name], in camelCase, separated by a comma and a space`},
		{"a call form with an empty place", secondForm, "  - foo(list, , size)\n", `line 8: calls: "" is not a parameter: want name or [name], in camelCase, separated by a comma and a space`},
		{"a call form with a capitalized argument", secondForm, "  - foo(List)\n", `line 8: calls: "List" is not a parameter: want name or [name], in camelCase, separated by a comma and a space`},
		{"a call form that names an argument twice", secondForm, "  - foo(list, [list])\n", "line 8: calls: \"list\" is named twice in `foo(list, [list])`"},
		{"a call form given twice", secondForm, secondForm + secondForm, "line 9: calls: `foo(list).size` is there twice"},

		{"an argument without a name", "  - name: second\n    type: Number", "  - type: Number", "line 13: the argument has no name"},
		{"an argument in no call form", "name: second", "name: third", `line 13: no call form has an argument "third"`},
		{"an argument with its brackets", "name: second", `name: "[second]"`, `line 13: no call form has an argument "[second]"`},
		{"an argument given twice", "name: second", "name: first", `line 13: the argument "first" is there twice`},
		{"an argument left out", "  - name: list\n    type: unknown\n    text: All values at once.\n", "", `line 9: arguments lacks "list", which a call form names`},
		{"arguments in another order", "first\n    type: String, Number or Boolean\n    text: \"The value to start with: any.\"\n  - name: second",
			"second\n  - name: first", `line 10: the argument "second" stands where the call forms name "first"`},
		{"no arguments", fooFile[strings.Index(fooFile, "arguments:"):strings.Index(fooFile, "returns:")], "", `line 6: the field arguments is missing, but a call form names "first"`},

		{"an unknown type", "type: unknown", "type: Text", `line 17: unknown type "Text"` + types},
		{"a type in lower case", "type: unknown", "type: string", `line 17: unknown type "string"` + types},
		{"unknown joined with a type", "type: unknown", "type: Number or unknown", `line 17: unknown type "Number or unknown"` + types},
		{"a type given twice", "type: unknown", "type: List or List", `line 17: unknown type "List or List"` + types},
		{"types without or", "type: unknown", "type: List, Point", `line 17: unknown type "List, Point"` + types},
		{"an unknown type of the result", "  type: String\n  text: \"`", "  type: Nothing\n  text: \"`", `line 20: unknown type "Nothing"` + types},
		{"a result without a text", "  type: String\n  text: \"`" + `\"\"` + "` or a path such as C:\\\\foo.\"", "  type: String", "line 19: returns has no text"},

		{"labels without brackets", labels, "labels: Documented", oneOrTwo},
		{"labels below their field", labels, "labels:\n  - Documented", oneOrTwo},
		{"no label", labels, "labels: []", oneOrTwo},
		{"three labels", labels, "labels: [Documented, Known from use, Observed in CALYPSO]", oneOrTwo},
		{"an unknown label", labels, "labels: [Documented, Known]", `line 22: unknown label "Known"; want Documented, Observed in CALYPSO or Known from use`},
		{"a label for names without a page", labels, "labels: [Not tested]", `line 22: unknown label "Not tested"; want Documented, Observed in CALYPSO or Known from use`},
		{"a label given twice", labels, "labels: [Documented, Documented]", `line 22: the label "Documented" is there twice`},
		{"Documented without a page", manual, "", "line 22: the label Documented needs the field manual"},
		{"a page without Documented", labels, "labels: [Known from use]", "line 23: manual goes only with the label Documented"},
		{"a manual page in another form", manual, "manual: page 67\n", `line 23: manual: want p. 1-N or pp. 1-N–1-M, got "page 67"`},
		{"a manual page with its section", manual, "manual: “Foo” (p. 1-67)\n", `line 23: manual: want p. 1-N or pp. 1-N–1-M, got "“Foo” (p. 1-67)"`},

		{"an old citation of another page", "old_citation: “Foo” (pp. 1-67–1-68)", "old_citation: “Foo” (p. 1-67)", `line 26: old_citation: want “Section” (pp. 1-67–1-68), with the pages of manual, got "“Foo” (p. 1-67)"`},
		{"an old citation without a section", "old_citation: “Foo” (pp. 1-67–1-68)", "old_citation: pp. 1-67–1-68", `line 26: old_citation: want “Section” (pp. 1-67–1-68), with the pages of manual, got "pp. 1-67–1-68"`},
		{"an old citation without manual", labels + "\n" + manual, "labels: [Known from use]\n", "line 25: old_citation goes only with the field manual"},

		{"repeats on another function", labels, "repeats: 2\n" + labels, "line 22: repeats goes only with inquireParameterList"},
	})
}

const listFile = `---
name: inquireParameterList
group: Made-up Functions
description: Asks for things.
calls:
  - inquireParameterList(parameterName, comment, ...)
arguments:
  - name: parameterName
  - name: comment
repeats: 2
labels: [Known from use]
---`

func TestParseFunctionFileRepeats(t *testing.T) {
	got, err := ParseFunctionFile("inquireParameterList.md", listFile)
	if err != nil {
		t.Fatal(err)
	}
	if got.Repeats != 2 {
		t.Errorf("Repeats = %d, want 2", got.Repeats)
	}
	for _, value := range []string{"3", "two", `"2"`, "", "2\n  2"} {
		_, err := ParseFunctionFile("inquireParameterList.md", strings.Replace(listFile, "repeats: 2", "repeats: "+value, 1))
		if want := "inquireParameterList.md: line 10: repeats: want 2, the number of arguments that repeat together"; err == nil || err.Error() != want {
			t.Errorf("repeats: %s: err = %v, want %s", value, err, want)
		}
	}
}

// What a file may leave out for now is missing, not wrong. Whether that is
// allowed is for the checks across files to say.
func TestParseFunctionFileMissingFields(t *testing.T) {
	got, err := ParseFunctionFile("inquireParameterList.md", listFile)
	if err != nil {
		t.Fatal(err)
	}
	argument := got.Arguments[1]
	for name, field := range map[string]Field{
		"task": got.Task, "manual": got.Manual, "warning": got.Warning, "old_notes": got.OldNotes, "old_citation": got.OldCitation,
		"an argument's type": argument.Type, "an argument's text": argument.Text,
	} {
		if !field.Missing() {
			t.Errorf("%s = %+v, want it missing", name, field)
		}
	}
	if argument.Name.Missing() || argument.Name.Line != 9 {
		t.Errorf("Name = %+v, want it on line 9", argument.Name)
	}
	if got.Returns != nil {
		t.Errorf("Returns = %+v, want none", got.Returns)
	}
	if got.Body != "" || got.BodyLine != 13 {
		t.Errorf("Body = %q on line %d, want none on line 13", got.Body, got.BodyLine)
	}
	want := `inquireParameterList.md: line 9: the argument "comment" has no type`
	if err := got.Errorf(argument.Name.Line, "the argument %q has no type", argument.Name.Text); err.Error() != want {
		t.Errorf("Errorf = %v, want %s", err, want)
	}

	got, err = ParseFunctionFile("foo.md", strings.Replace(fooFile, "  type: String\n  text: \"`", "  text: \"`", 1))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Returns.Type.Missing() || got.Returns.Line != 19 {
		t.Errorf("Returns = %+v, want its type missing and line 19", got.Returns)
	}
}

// A function that nobody knows how to call has a file without a card. A part of
// a card is still a mistake.
func TestParseFunctionFileWithoutACard(t *testing.T) {
	const bare = "---\nname: foo\ngroup: Made-up Functions\ntask: Try things out\n---\n"
	got, err := ParseFunctionFile("foo.md", bare)
	if err != nil {
		t.Fatal(err)
	}
	if got.HasCard() {
		t.Errorf("HasCard = true for %+v", got)
	}
	if !fooWant.HasCard() {
		t.Error("HasCard = false for a complete file")
	}
	for _, tt := range []struct{ add, want string }{
		{"description: Foos.\n", "line 6: the field calls is missing"},
		{"calls:\n  - foo()\n", "line 7: the field description is missing"},
		{"labels: [Known from use]\n", "line 6: the field description is missing"},
		{"manual: p. 1-64\n", "line 6: the field description is missing"},
		{"returns:\n  text: Foo.\n", "line 7: the field description is missing"},
		{"arguments:\n  - name: first\n", "line 7: the field description is missing"},
	} {
		_, err := ParseFunctionFile("foo.md", strings.Replace(bare, "task: Try things out\n", "task: Try things out\n"+tt.add, 1))
		if want := "foo.md: " + tt.want; err == nil || err.Error() != want {
			t.Errorf("with %q: err = %v, want %s", tt.add, err, want)
		}
	}
}

func TestReadFunctionFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foo.md")
	if err := os.WriteFile(path, []byte(fooFile), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFunctionFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := fooWant
	want.Path = path
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadFunctionFile = %+v, want %+v", got, want)
	}
	if _, err := ReadFunctionFile(path + "x"); err == nil {
		t.Error("ReadFunctionFile on a missing file returned no error")
	}
	if _, err := ParseFunctionFile("foo.txt", fooFile); err == nil || err.Error() != `foo.txt: line 2: the name "foo" is not the file's name, "foo.txt"` {
		t.Errorf("a file that is no .md: err = %v", err)
	}
}

func TestParseFunctionFileTakesTypes(t *testing.T) {
	for _, types := range []string{"Any", "Point", "List or Point", "String, Number or Boolean", "String or Number or Boolean"} {
		got, err := ParseFunctionFile("foo.md", strings.Replace(fooFile, "type: unknown", "type: "+types, 1))
		if err != nil {
			t.Errorf("%s: %v", types, err)
		} else if got.Arguments[2].Type.Text != types {
			t.Errorf("Type = %q, want %q", got.Arguments[2].Type.Text, types)
		}
	}
}
