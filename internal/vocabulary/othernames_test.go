package vocabulary

import (
	"reflect"
	"strings"
	"testing"
)

const otherPage = `# Names without a page

What this page is for.

## Undocumented functions

| Name | Group | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- | --- |
| ` + "`foo`" + ` | Foo Functions | — | — | — | — |
| ` + "`bar`" + ` | Foo Functions | Returns 1. | Observed in CALYPSO | no | It ran once. |

## DMIS names

| Name | Group | Callable | Notes |
| --- | --- | --- | --- |
| ` + "`baz`" + ` | DMIS | — | — |
| ` + "`Qux`" + ` | DMIS | DMIS preprocessor only | See [baz](baz.md). |

## Word operators

| Name | Group | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| ` + "`and`" + ` | Operators | Documented | no | — |

## Block names

| Name | Group | Evidence status | Notes |
| --- | --- | --- | --- |
| ` + "`for_next`" + ` | Loops | Observed in CALYPSO | — |
`

var otherWant = OtherNames{Path: "other-names.md", Names: []OtherName{
	{Name: Field{"foo", 9}, Kind: UndocumentedFunction, Group: "Foo Functions", Status: NeitherLabel},
	{Name: Field{"bar", 10}, Kind: UndocumentedFunction, Group: "Foo Functions", Description: "Returns 1.", Status: Observed, Notes: "It ran once.", Outside: true},
	{Name: Field{"baz", 16}, Kind: BuiltInFunction, Group: "DMIS", Status: NeitherLabel},
	{Name: Field{"Qux", 17}, Kind: PreprocessorName, Group: "DMIS", Status: NeitherLabel, Notes: "See [baz](baz.md).", Outside: true},
	{Name: Field{"and", 23}, Kind: WordOperator, Group: "Operators", Status: Documented, Outside: true},
	{Name: Field{"for_next", 29}, Kind: BlockName, Group: "Loops", Status: Observed},
}}

func TestParseOtherNames(t *testing.T) {
	for _, page := range []string{otherPage, strings.ReplaceAll(otherPage, "\n", "\r\n")} {
		got, err := ParseOtherNames("other-names.md", page)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, otherWant) {
			t.Errorf("ParseOtherNames = %+v\nwant %+v", got, otherWant)
		}
	}
}

// A row takes the new labels too. A dash still means that no label fits.
func TestParseOtherNamesTakesTheNewLabels(t *testing.T) {
	page := strings.NewReplacer(
		"| — | — | — | — |", "| — | Not tested | — | — |",
		"| Returns 1. | Observed in CALYPSO |", "| Returns 1. | Known from use |",
	).Replace(otherPage)
	got, err := ParseOtherNames("other-names.md", page)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []Status{NotTested, KnownFromUse, NeitherLabel} {
		if got.Names[i].Status != want {
			t.Errorf("status of %s = %q, want %q", got.Names[i].Name.Text, got.Names[i].Status, want)
		}
	}
}

func TestParseOtherNamesRejects(t *testing.T) {
	const (
		foo  = "| `foo` | Foo Functions | — | — | — | — |"
		baz  = "| `baz` | DMIS | — | — |"
		loop = "| `for_next` | Loops | Observed in CALYPSO | — |"
	)
	for _, tt := range []struct{ name, old, new, want string }{
		{"a malformed table", foo, "| `foo` |", "line 9: 1 cells, want 6"},
		{"a table in another section", "## DMIS names", "## Foo", `line 14: a table stands under "Foo", want one of "Undocumented functions", "DMIS names", "Word operators", "Block names"`},
		{"an unknown column", "| Callable | Notes |\n| --- | --- | --- | --- |\n" + baz, "| Tables | Notes |\n| --- | --- | --- | --- |\n" + baz, `line 14: unknown column "Tables"; want Name, Group, Notes, and Description, Evidence status or Callable if need be`},
		{"a column given twice", "| Name | Group | Evidence status | Notes |", "| Name | Group | Notes | Notes |", `line 27: the column "Notes" is there twice`},
		{"a missing column", "| Name | Group | Evidence status | Notes |", "| Name | Evidence status | Description | Notes |", `line 27: the column "Group" is missing`},
		{"a name that is no code", foo, "| foo | Foo Functions | — | — | — | — |", `line 9: Name: want one code span, got "foo"`},
		{"a name that is none", foo, "| `foo bar` | Foo Functions | — | — | — | — |", `line 9: "foo bar" is not a name`},
		{"no group", foo, "| `foo` | — | — | — | — | — |", "line 9: Group: want the name of a group"},
		{"an empty group", foo, "| `foo` |  | — | — | — | — |", "line 9: Group: want the name of a group"},
		{"empty notes", baz, "| `baz` | DMIS | — |  |", "line 16: Notes: the cell is empty"},
		{"a description without a full stop", "Returns 1.", "Returns 1", `line 10: Description: want one sentence or —, got "Returns 1"`},
		{"a description that nothing backs", foo, "| `foo` | Foo Functions | Foos. | — | — | — |", "line 9: Description: a name without an evidence status has none"},
		{"a description of a function that is not tested", foo, "| `foo` | Foo Functions | Foos. | Not tested | — | — |", "line 9: Description: a name that is not tested has none"},
		{"a word operator that is not tested", "| Documented | no |", "| Not tested | no |", `line 23: "and" is no function, so it cannot be "Not tested"`},
		{"an unknown status", "| Observed in CALYPSO | no |", "| Observed | no |", `line 10: Evidence status: want Documented, Observed in CALYPSO, Known from use, Not tested or —, got "Observed"`},
		{"a documented function", foo, "| `foo` | Foo Functions | — | Documented | — | — |", "line 9: the manual documents \"foo\", so it needs a file of its own"},
		{"a word operator without a status", "| Documented | no |", "| — | no |", `line 23: "and" needs an evidence status`},
		{"a block name without a status", loop, "| `for_next` | Loops | — | — |", `line 29: "for_next" needs an evidence status`},
		{"an unknown word under Callable", foo, "| `foo` | Foo Functions | — | — | yes | — |", `line 9: Callable: want no, DMIS preprocessor only or —, got "yes"`},
		{"a preprocessor name in another section", foo, "| `foo` | Foo Functions | — | — | DMIS preprocessor only | — |", `line 9: a name that only the DMIS preprocessor has stands under "DMIS names"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(otherPage, tt.old) {
				t.Fatalf("otherPage lost %q", tt.old)
			}
			_, err := ParseOtherNames("other-names.md", strings.Replace(otherPage, tt.old, tt.new, 1))
			if want := "other-names.md: " + tt.want; err == nil || err.Error() != want {
				t.Errorf("err = %v\nwant  %s", err, want)
			}
		})
	}
}
