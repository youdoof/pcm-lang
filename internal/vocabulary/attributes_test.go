package vocabulary

import (
	"reflect"
	"strings"
	"testing"
)

const (
	diameterRow = "| `diameter` | `getActual`, `getNominal` | Diameter. | “Actual” (p. 1-88) | Documented | — |\n"
	probeRow    = "| `diameter` | `getProbe` | Stylus diameter. | “Travel” (p. 1-110) | Documented | A note. |\n"
	focusRow    = "| `focus1X` | `getActual` | X of the first focus. | “Actual” (p. 1-88) | Documented | — |\n"

	attributesHead = "| Attribute | Functions | Description | Manual citation | Evidence status | Notes |\n" +
		"| --- | --- | --- | --- | --- | --- |\n"
	attributesFixture = "# Attributes\n\nProse.\n\n" +
		"## Features\n\n" + attributesHead + diameterRow + focusRow +
		"\n## Styli\n\n" + attributesHead + probeRow
)

func TestParseAttributes(t *testing.T) {
	want := []Attribute{
		{"diameter", []string{"getActual", "getNominal"}, "Diameter.", "“Actual” (p. 1-88)", Documented, "", "", false},
		{"focus1X", []string{"getActual"}, "X of the first focus.", "“Actual” (p. 1-88)", Documented, "", "", false},
		{"diameter", []string{"getProbe"}, "Stylus diameter.", "“Travel” (p. 1-110)", Documented, "A note.", "", false},
	}
	// A Windows checkout with line-ending conversion gives the page CRLF.
	for _, page := range []string{attributesFixture, strings.ReplaceAll(attributesFixture, "\n", "\r\n")} {
		got, err := ParseAttributes(page)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ParseAttributes = %+v, want %+v", got, want)
		}
	}
}

func TestParseAttributesRejects(t *testing.T) {
	tests := []struct{ name, old, new, want string }{
		{"a missing cell", focusRow, "| `focus1X` | `getActual` |\n", "line 10: 2 cells, want 6"},
		{"another header", "| Attribute | Functions |", "| Attribute | Function |", `line 7: the columns of "Features" are`},
		{"a name with no code span", "| `focus1X` |", "| focus1X |", "line 10: Attribute: want one code span"},
		{"a name with its dot", "| `focus1X` |", "| `.focus1X` |", `line 10: ".focus1X" is not an attribute name`},
		{"a range of names", "| `focus1X` |", "| `meas1 ... meas5` |", `line 10: "meas1 ... meas5" is not an attribute name`},
		{"no function", "| `focus1X` | `getActual` |", "| `focus1X` | — |", "line 10: Functions: want code spans joined by commas"},
		{"functions in one code span", "`getActual`, `getNominal`", "`getActual, getNominal`", "line 9: Functions: want code spans joined by commas"},
		{"functions with no comma", "`getActual`, `getNominal`", "`getActual` `getNominal`", "line 9: Functions: want code spans joined by commas"},
		{"a function named twice in a row", "`getActual`, `getNominal`", "`getActual`, `getActual`", `line 9: "diameter" is listed twice for "getActual"`},
		{"a function named twice for an attribute", "| `getProbe` |", "| `getNominal` |", `line 16: "diameter" is listed twice for "getNominal"`},
		{"no description", "| X of the first focus. |", "| — |", "line 10: Description: want one sentence"},
		{"a citation", "(p. 1-110)", "(p. 110)", "line 16: Manual citation: want"},
		{"a row the manual does not back", "| “Travel” (p. 1-110) | Documented |", "| — | Observed in CALYPSO |", "line 16: an attribute needs a manual citation"},
		{"a status", "| Documented | A note. |", "| Manual | A note. |", `line 16: unknown evidence status "Manual"`},
		{"an empty note", "| A note. |", "| |", "line 16: Notes: want a sentence or a dash"},
	}
	for _, tt := range tests {
		if !strings.Contains(attributesFixture, tt.old) {
			t.Errorf("%s: the fixture lost %q", tt.name, tt.old)
			continue
		}
		_, err := ParseAttributes(strings.Replace(attributesFixture, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
	if _, err := ParseAttributes("# Attributes\n"); err == nil || !strings.Contains(err.Error(), "the page holds no table") {
		t.Errorf("a page with no tables: err = %v", err)
	}
}

const valuesFixture = "# Attributes\n\n## Not in the manual\n\n" +
	"### Strings\n\n" + valuesHead +
	"| `.hash` | A *Number*. | `bar` | A *Number* |\n" +
	"| `.size` | The number of characters. | `foo` | 3 |\n" +
	"\n### Numbers\n\n" + valuesHead +
	"| `.even` | **Not tested** |  |  |\n" +
	"| `.exp` | **Not verified:** The power. Use `exp`. |  |  |\n" +
	"| `.asString` | A *String*. **Not verified:** When the `d` is there. | 2.5 | `2.5d` |\n" +
	"\n### Booleans\n\n" + valuesHead +
	"| `.isString` | Whether it is a *String*. | `bar` | `true` |\n" +
	"\n### Lists\n\n" + valuesHead +
	"| `.removeFirst` | Takes it off. | `list(1,2)` | **Not verified:** The shorter *List* |\n" +
	"| `.size` | The number of items. | `list(1,2)` | 2 |\n" +
	"\n## Features\n\n" + attributesHead + diameterRow

const valuesHead = "| Attribute | What it gives | `foo` | Result |\n| --- | --- | --- | --- |\n"

// The tables under the four kinds of values hold what the manual does not have.
// A row of theirs is known from use unless it says that it is not.
func TestParseAttributesNotInTheManual(t *testing.T) {
	want := []Attribute{
		{Name: "hash", Values: "Strings", Description: "A *Number*."},
		{Name: "size", Values: "Strings", Description: "The number of characters."},
		{Name: "even", Values: "Numbers", Description: "**Not tested**", Unsure: true},
		{Name: "exp", Values: "Numbers", Description: "**Not verified:** The power. Use `exp`.", Unsure: true},
		{Name: "asString", Values: "Numbers", Description: "A *String*. **Not verified:** When the `d` is there.", Unsure: true},
		{Name: "isString", Values: "Booleans", Description: "Whether it is a *String*."},
		{Name: "removeFirst", Values: "Lists", Description: "Takes it off.", Unsure: true},
		{Name: "size", Values: "Lists", Description: "The number of items."},
		{Name: "diameter", Functions: []string{"getActual", "getNominal"}, Description: "Diameter.",
			Citation: "“Actual” (p. 1-88)", Status: Documented},
	}
	got, err := ParseAttributes(valuesFixture)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseAttributes = %+v\nwant %+v", got, want)
	}
}

func TestParseAttributesNotInTheManualRejects(t *testing.T) {
	const hash = "| `.hash` | A *Number*. | `bar` | A *Number* |"
	tests := []struct{ name, old, new, want string }{
		{"a missing cell", hash, "| `.hash` | A *Number*. | `bar` |", "line 9: 3 cells, want 4"},
		{"a name with no code span", "| `.hash` |", "| .hash |", "line 9: Attribute: want one code span"},
		{"a name without its dot", "| `.hash` |", "| `hash` |", `line 9: "hash" is not an attribute name with its dot`},
		{"two names", "| `.hash` |", "| `.hash.size` |", `line 9: ".hash.size" is not an attribute name with its dot`},
		{"no description", "| A *Number*. |", "|  |", "line 9: What it gives: want sentences"},
		{"a description that does not end", "| A *Number*. |", "| A *Number* |", "line 9: What it gives: want sentences"},
		{"no value", "| `bar` | A *Number* |", "|  | A *Number* |", "line 9: want a value and its result"},
		{"no result", "| `bar` | A *Number* |", "| `bar` |  |", "line 9: want a value and its result"},
		{"no example in a row that is sure", "| `bar` | A *Number* |", "|  |  |", "line 9: want a value and its result"},
		{"half an example in a row that is not", "Use `exp`. |  |", "Use `exp`. | 2 |", "line 17: want a value and its result"},
		{"an example that is not tested", "| **Not tested** |  |  |", "| **Not tested** | 2 | `true` |", "line 16: a row that is **Not tested** has no example"},
		{"a mark that is not bold", "| **Not tested** |", "| Not tested. |", "line 16: want **Not tested** alone in What it gives, or **Not verified:** and what is open"},
		{"a mark with more beside it", "| **Not tested** |", "| **Not tested** Even. |", "line 16: want **Not tested** alone"},
		{"a mark in another cell", "| 2.5 | `2.5d` |", "| 2.5 | **Not tested** |", "line 18: want **Not tested** alone"},
		{"a mark that says nothing", "**Not verified:** The shorter *List*", "**Not verified:**", "line 30: want **Not tested** alone"},
		{"a mark without its colon", "**Not verified:** The shorter", "**Not verified** The shorter", "line 30: want **Not tested** alone"},
		{"a name twice for one kind", "| `.hash` |", "| `.size` |", `line 10: "size" is listed twice under "Strings"`},
		{"another heading", "### Lists", "### Points", `line 28: the columns of "Points" are`},
		{"a table of the manual's", valuesHead + "| `.isString` | Whether it is a *String*. | `bar` | `true` |\n", attributesHead + diameterRow, `line 22: the columns of "Booleans" are`},
	}
	for _, tt := range tests {
		if !strings.Contains(valuesFixture, tt.old) {
			t.Errorf("%s: the fixture lost %q", tt.name, tt.old)
			continue
		}
		_, err := ParseAttributes(strings.Replace(valuesFixture, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}

func TestReadAttributesMissingPage(t *testing.T) {
	if _, err := ReadAttributes("no-such-page.md"); err == nil {
		t.Error("ReadAttributes on a missing page returned no error")
	}
}
