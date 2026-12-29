package vocabulary

import (
	"reflect"
	"strings"
	"testing"
)

const (
	functionsHeader = "| Name | Call | Description | Category | Manual citation | Evidence status | Notes |\n" +
		"| --- | --- | --- | --- | --- | --- | --- |\n"
	lenRow     = "| `len` | `len(text)` | Counts characters. | String | “Strings” (p. 1-65) | Documented | — |\n"
	convertRow = "| `convert` | — | — | General math | — | Neither label | — |\n"
	pointRow   = "| `curvePoint` | — | Runs. | Plan | — | Observed in CALYPSO | A note. |\n"

	functionsFixture = "# Functions\n\n## Counts\n\n| Group | Names |\n| --- | --- |\n| All | 3 |\n\n" +
		"## Strings\n\n" + functionsHeader + lenRow + convertRow +
		"\n## Plan\n\n" + functionsHeader + pointRow
)

func TestParseFunctions(t *testing.T) {
	want := []Function{
		{Line: 13, Section: "Strings", Name: "len", Kind: BuiltInFunction, Calls: []string{"len(text)"}, Description: "Counts characters.",
			Category: "String", Citation: "“Strings” (p. 1-65)", Status: Documented},
		{Line: 14, Section: "Strings", Name: "convert", Kind: UndocumentedFunction, Category: "General math", Status: NeitherLabel},
		{Line: 20, Section: "Plan", Name: "curvePoint", Kind: UndocumentedFunction, Description: "Runs.", Category: "Plan", Status: Observed, Notes: "A note."},
	}
	// A page may order its columns as it likes, and a Windows checkout with
	// line-ending conversion gives it CRLF.
	reordered := strings.Replace(functionsFixture, functionsHeader+lenRow+convertRow,
		"| Notes | Call | Evidence status | Name | Manual citation | Category | Description |\n"+
			"| --- | --- | --- | --- | --- | --- | --- |\n"+
			"| — | `len(text)` | Documented | `len` | “Strings” (p. 1-65) | String | Counts characters. |\n"+
			"| — | — | Neither label | `convert` | — | General math | — |\n", 1)
	for _, page := range []string{functionsFixture, reordered, strings.ReplaceAll(functionsFixture, "\n", "\r\n")} {
		got, err := ParseFunctions(page)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ParseFunctions = %+v, want %+v", got, want)
		}
	}
}

// A function with a file of its own has a name that links to it, so that a
// reader on GitHub finds it. The link is no part of the name.
func TestParseFunctionsOwnFile(t *testing.T) {
	linked := strings.Replace(functionsFixture, "| `len` |", "| [`len`](functions/len.md) |", 1)
	got, err := ParseFunctions(linked)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Name != "len" || !got[0].OwnFile {
		t.Errorf("linked row: Name = %q, OwnFile = %v, want len, true", got[0].Name, got[0].OwnFile)
	}
	if got[1].OwnFile {
		t.Errorf("%s: OwnFile = true for a name without a link", got[1].Name)
	}
}

func TestParseFunctionsCallNotation(t *testing.T) {
	tests := []struct {
		name, cell string
		want       []string
	}{
		{"no parameters", "`len()`", []string{"len()"}},
		{"optional last", "`len(text, [size], [places])`", []string{"len(text, [size], [places])"}},
		{"optional first", "`len([startIndex], text, search)`", []string{"len([startIndex], text, search)"}},
		{"repeated", "`len(value, ...)`", []string{"len(value, ...)"}},
		{"optional and repeated", "`len(file, [value], ...)`", []string{"len(file, [value], ...)"}},
		{"several forms", "`len()`<br>`len(x, y1)`", []string{"len()", "len(x, y1)"}},
		{"trailing attribute", "`len(feature, [loopIndex]).attribute`", []string{"len(feature, [loopIndex]).attribute"}},
	}
	for _, tt := range tests {
		got, err := ParseFunctions(strings.Replace(functionsFixture, "`len(text)`", tt.cell, 1))
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
		} else if !reflect.DeepEqual(got[0].Calls, tt.want) {
			t.Errorf("%s: Calls = %q, want %q", tt.name, got[0].Calls, tt.want)
		}
	}
}

func TestParseFunctionsRejects(t *testing.T) {
	const notation = "line 13: Call: "
	tests := []struct{ name, old, new, want string }{
		{"a call with no code span", "`len(text)`", "len(text)", notation + "want code spans joined by <br>"},
		{"an empty call", "`len(text)`", "", notation + "want code spans joined by <br>"},
		{"forms joined by a comma", "`len(text)`", "`len()`, `len(text)`", notation + "want code spans joined by <br>"},
		{"another function's call", "`len(text)`", "`length(text)`", notation + "`length(text)` does not call `len`"},
		{"no parentheses", "`len(text)`", "`len`", notation + "`len` does not call `len`"},
		{"an unclosed call", "`len(text)`", "`len(text`", notation + "`len(text` has no closing parenthesis"},
		{"text after the call", "`len(text)`", "`len(text) + 1`", notation + "`len(text) + 1` ends with"},
		{"two attributes", "`len(text)`", "`len(text).a.b`", notation + "`len(text).a.b` ends with"},
		{"a semicolon", "`len(text)`", "`len(text; size)`", notation + `"text; size" is not a parameter`},
		{"no space after a comma", "`len(text)`", "`len(text,size)`", notation + `"text,size" is not a parameter`},
		{"a comma inside the brackets", "`len(text)`", "`len(text[, size])`", notation + `"text[" is not a parameter`},
		{"an unclosed bracket", "`len(text)`", "`len([text)`", notation + `"[text" is not a parameter`},
		{"a capitalized parameter", "`len(text)`", "`len(Text)`", notation + `"Text" is not a parameter`},
		{"an underscore", "`len(text)`", "`len(file_name)`", notation + `"file_name" is not a parameter`},
		{"a quoted parameter", "`len(text)`", "`len(\"text\")`", notation + "\"\\\"text\\\"\" is not a parameter"},
		{"a missing parameter", "`len(text)`", "`len(text, , size)`", notation + `"" is not a parameter`},
		{"nothing to repeat", "`len(text)`", "`len(...)`", notation + "`len(...)`: ... repeats the parameter before it and comes last"},
		{"a repeat in the middle", "`len(text)`", "`len(text, ..., last)`", notation + "`len(text, ..., last)`: ... repeats the parameter before it and comes last"},
		{"a parameter named twice", "`len(text)`", "`len(text, [text])`", notation + `"text" is named twice`},
		{"a form listed twice", "`len(text)`", "`len(text)`<br>`len(text)`", notation + "`len(text)` is listed twice"},
		{"a call the manual does not give", "| `curvePoint` | — |", "| `curvePoint` | `curvePoint()` |", "line 20: Call: a call form needs a manual citation"},
		{"a description that is no sentence", "Counts characters.", "Counts characters", `line 13: Description: want one sentence or —, got "Counts characters"`},
		{"an empty description", "Counts characters.", "", `line 13: Description: want one sentence or —, got ""`},
		{"a description nothing supports", "| `convert` | — | — |", "| `convert` | — | Converts. |", `line 14: Description: a row with status "Neither label" has none`},
		{"a name with no code span", "| `len` |", "| len |", "line 13: Name: want one code span"},
		{"a name that is no name", "| `len` |", "| `len()` |", `line 13: "len()" is not a name`},
		{"a link to another function's file", "| `len` |", "| [`len`](functions/val.md) |", "line 13: Name: want a link to functions/len.md"},
		{"a link without a code span", "| `len` |", "| [len](functions/len.md) |", "line 13: Name: want one code span"},
		{"an empty category", "| String |", "|  |", "line 13: Category: the cell is empty"},
		{"empty notes", "| A note. |", "|  |", "line 20: Notes: the cell is empty"},
		{"a status", "| Documented |", "| Known |", `line 13: unknown evidence status "Known"`},
		{"a lost column", "| Name | Call |", "| Name | Calls |", `line 11: the columns of "Strings" are`},
		{"names in the counts table", "| Group | Names |", "| Group | Name |", `line 5: the columns of "Counts" are`},
	}
	for _, tt := range tests {
		if !strings.Contains(functionsFixture, tt.old) {
			t.Errorf("%s: the fixture lost %q", tt.name, tt.old)
			continue
		}
		_, err := ParseFunctions(strings.Replace(functionsFixture, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}

// The section, the name and the citation decide what a row is, never its
// category: a new category must not change how a highlighter colours the name.
func TestParseFunctionsKind(t *testing.T) {
	uncited := func(name, status string) string {
		return "| `" + name + "` | — | — | A category | — | " + status + " | — |\n"
	}
	cited := "| `bitAnd` | — | — | A category | “Bits” (p. 1-63) | Documented | — |\n"
	section := func(name string, rows ...string) string {
		return "## " + name + "\n\n" + functionsHeader + strings.Join(rows, "") + "\n"
	}
	subsection := func(name string, rows ...string) string { return "#" + section(name, rows...) }
	functions, err := ParseFunctions(section("Mathematical Functions", uncited("abs", "Neither label")) +
		"## Not in the Editor’s List\n\nProse.\n\n" +
		subsection("Private", uncited("setOffset", "Neither label")) +
		subsection("Internal", uncited("runCode", "Neither label"), uncited("ranCode", "Observed in CALYPSO"), cited) +
		subsection("DMIS", uncited("goHome", "Neither label")) +
		section("Conditions / Loops", uncited("for_next", "Observed in CALYPSO")) +
		subsection("DMIS Preprocessor", uncited("P1", "Neither label")) +
		section("Operators", uncited("and", "Observed in CALYPSO"), uncited("not", "Observed in CALYPSO"), uncited("or", "Observed in CALYPSO")))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]FunctionKind{
		"abs": UndocumentedFunction, "setOffset": UndocumentedFunction, "runCode": UndocumentedFunction,
		"ranCode": UndocumentedFunction, // a run is not the manual
		"bitAnd":  BuiltInFunction, "goHome": BuiltInFunction,
		"for_next": BlockName, "P1": PreprocessorName,
		"and": WordOperator, "or": WordOperator, "not": WordOperator,
	}
	if len(functions) != len(want) {
		t.Errorf("%d rows, want %d", len(functions), len(want))
	}
	for _, function := range functions {
		if function.Kind != want[function.Name] {
			t.Errorf("%s is a %q, want %q", function.Name, function.Kind, want[function.Name])
		}
	}
}
