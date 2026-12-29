package vocabulary

import (
	"slices"
	"strings"
	"testing"
)

const (
	wordRow     = "| `if` | `if` | opens | Starts a branch. | “Loops” (p. 1-126) | Documented | [If](control-flow.md#if) |\n"
	closeRow    = "| `endif` | `if` | closes | Ends it. | “Loops” (pp. 1-126–1-127) | Observed in CALYPSO | [If](control-flow.md#if) |\n"
	gotoRow     = "| `goto` | — | stands alone | Jumps. | — | Observed in CALYPSO | [Jump](control-flow.md#jump) |\n"
	operatorRow = "| `<=` | Comparison | At most. | “Operators” (p. 1-61) | Documented | [Order](expressions.md#order) |\n"
	valueRow    = "| `pi` | Number | The number π. | — | Observed in CALYPSO | [Lookup](parameters.md#lookup) |\n"

	keywordsFixture = "# Keywords\n\nProse with | a bar.\n\n" +
		"## Statement words\n\n" +
		"| Word | Block | Role | Description | Manual citation | Evidence status | See |\n" +
		"| --- | --- | --- | --- | --- | --- | --- |\n" + wordRow + closeRow + gotoRow +
		"\n## Operators\n\n" +
		"| Operator | Group | Description | Manual citation | Evidence status | See |\n" +
		"| --- | --- | --- | --- | --- | --- |\n" + operatorRow +
		"\n## Built-in values\n\n" +
		"| Value | Kind | Description | Manual citation | Evidence status | See |\n" +
		"| --- | --- | --- | --- | --- | --- |\n" + valueRow + "\nMore prose.\n"
)

func TestParseKeywords(t *testing.T) {
	loops := Entry{"Starts a branch.", "“Loops” (p. 1-126)", Documented, "[If](control-flow.md#if)"}
	ends := Entry{"Ends it.", "“Loops” (pp. 1-126–1-127)", Observed, "[If](control-flow.md#if)"}
	jumps := Entry{"Jumps.", "", Observed, "[Jump](control-flow.md#jump)"}
	// A Windows checkout with line-ending conversion gives the page CRLF.
	for _, page := range []string{keywordsFixture, strings.ReplaceAll(keywordsFixture, "\n", "\r\n")} {
		got, err := ParseKeywords(page)
		if err != nil {
			t.Fatal(err)
		}
		if want := []Word{{"if", "if", Opens, loops}, {"endif", "if", Closes, ends}, {"goto", "", StandsAlone, jumps}}; !slices.Equal(got.Words, want) {
			t.Errorf("Words = %+v, want %+v", got.Words, want)
		}
		if want := []Operator{{"<=", Comparison, Entry{"At most.", "“Operators” (p. 1-61)", Documented, "[Order](expressions.md#order)"}}}; !slices.Equal(got.Operators, want) {
			t.Errorf("Operators = %+v, want %+v", got.Operators, want)
		}
		if want := []Value{{"pi", Number, Entry{"The number π.", "", Observed, "[Lookup](parameters.md#lookup)"}}}; !slices.Equal(got.Values, want) {
			t.Errorf("Values = %+v, want %+v", got.Values, want)
		}
	}
}

func TestParseKeywordsRejects(t *testing.T) {
	tests := []struct{ name, old, new, want string }{
		{"a missing cell", gotoRow, "| `goto` | — | stands alone |\n", "line 11: 3 cells, want 7"},
		{"a row with no closing bar", gotoRow, strings.TrimSuffix(gotoRow, " |\n") + "\n", "line 11: a table row must start and end with |"},
		{"a row with no opening bar", gotoRow, strings.TrimPrefix(gotoRow, "| "), "line 11: a table row must start and end with |"},
		{"no line under the header", "| --- | --- | --- | --- | --- | --- | --- |\n", "", "line 8: want the | --- | line under the table header"},
		{"another header", "| Word | Block |", "| Word | Blocks |", `line 7: the columns of "Statement words" are`},
		{"a word with no code span", "| `goto` |", "| goto |", "line 11: Word: want one code span"},
		{"a word that is no word", "| `goto` |", "| `go to` |", `line 11: "go to" is not a word`},
		{"an operator that is neither symbol nor word", "| `<=` |", "| `<a` |", `line 17: "<a" is not an operator`},
		{"a role", "| stands alone |", "| alone |", `line 11: unknown role "alone"`},
		{"a block word with no block", closeRow, strings.Replace(closeRow, "| `if` |", "| — |", 1), `line 10: "endif" closes a block but names none`},
		{"a lone word with a block", "| — | stands", "| `if` | stands", `line 11: "goto" stands alone but names a block`},
		{"an opener of another block", "| `if` | opens", "| `for` | opens", `line 9: "if" opens block "for"`},
		{"a block nothing opens", wordRow, "", `line 9: no row opens block "if"`},
		{"a block nothing closes", closeRow, "", `no row closes block "if"`},
		{"a block closed twice", closeRow, closeRow + strings.Replace(closeRow, "endif", "fi", 1), `line 11: block "if" closes twice`},
		{"a word listed twice in a block", closeRow, closeRow + strings.Replace(closeRow, "closes", "branches", 1), `line 11: "endif" is listed twice in block "if"`},
		{"a value listed twice", valueRow, valueRow + valueRow, `line 24: "pi" is listed twice`},
		{"a name in two tables", "| `pi` |", "| `if` |", `line 23: "if" is listed twice`},
		{"a group", "| Comparison |", "| Compare |", `line 17: unknown group "Compare"`},
		{"a kind", "| Number |", "| Text |", `line 23: unknown kind "Text"`},
		{"no description", "| Jumps. |", "| — |", "line 11: Description: want one sentence"},
		{"a citation", "(p. 1-61)", "(p. 61)", "line 17: Manual citation: want"},
		{"a status", "| Observed in CALYPSO | [Jump]", "| Observed | [Jump]", `line 11: unknown evidence status "Observed"`},
		{"a Documented row with no citation", "| Observed in CALYPSO | [Jump]", "| Documented | [Jump]", "line 11: a Documented row needs a manual citation"},
		{"a cited row with neither label", "| Documented | [Order]", "| Neither label | [Order]", `line 17: a row with a manual citation is not "Neither label"`},
		{"a cited row that is not tested", "| Documented | [Order]", "| Not tested | [Order]", `line 17: a row with a manual citation is not "Not tested"`},
		{"a link", "[Jump](control-flow.md#jump)", "control-flow.md", "line 11: See: want one link"},
		{"a lost section", "## Operators", "## Symbols", `line 15: section "Symbols" holds a table`},
		{"a second table", "\nMore prose.\n", "\nMore prose.\n\n| A |\n| --- |\n", `line 27: section "Built-in values" holds a second table`},
	}
	for _, tt := range tests {
		if !strings.Contains(keywordsFixture, tt.old) {
			t.Errorf("%s: the fixture lost %q", tt.name, tt.old)
			continue
		}
		_, err := ParseKeywords(strings.Replace(keywordsFixture, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
	for _, status := range []Status{KnownFromUse, NotTested} {
		keywords, err := ParseKeywords(strings.Replace(keywordsFixture, "| Observed in CALYPSO | [Jump]", "| "+string(status)+" | [Jump]", 1))
		if err != nil {
			t.Error(err)
		} else if got := keywords.Words[len(keywords.Words)-1].Status; got != status {
			t.Errorf("status = %q, want %q", got, status)
		}
	}
	if _, err := ParseKeywords("# Keywords\n"); err == nil || !strings.Contains(err.Error(), `section "Statement words" holds no table`) {
		t.Errorf("a page with no tables: err = %v", err)
	}
}

func TestReadKeywordsMissingPage(t *testing.T) {
	if _, err := ReadKeywords("no-such-page.md"); err == nil {
		t.Error("ReadKeywords on a missing page returned no error")
	}
}
