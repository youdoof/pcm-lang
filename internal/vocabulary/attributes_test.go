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
		{"diameter", []string{"getActual", "getNominal"}, "Diameter.", "“Actual” (p. 1-88)", Documented, ""},
		{"focus1X", []string{"getActual"}, "X of the first focus.", "“Actual” (p. 1-88)", Documented, ""},
		{"diameter", []string{"getProbe"}, "Stylus diameter.", "“Travel” (p. 1-110)", Documented, "A note."},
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

func TestReadAttributesMissingPage(t *testing.T) {
	if _, err := ReadAttributes("no-such-page.md"); err == nil {
		t.Error("ReadAttributes on a missing page returned no error")
	}
}
