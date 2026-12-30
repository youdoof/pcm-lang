package vocabulary

import (
	"reflect"
	"strings"
	"testing"
)

const otherPage = `# Names without a page

What this page is for.

## Undocumented functions

| Name | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| ` + "`foo`" + ` | — | Not tested | — | — |
| ` + "`bar`" + ` | Returns 1. | Observed in CALYPSO | no | It ran once. |

## DMIS names

| Name | Callable | Notes |
| --- | --- | --- |
| ` + "`baz`" + ` | — | — |
| ` + "`Qux`" + ` | DMIS preprocessor only | See [baz](baz.md). |

## Word operators

| Name | Evidence status | Callable | Notes |
| --- | --- | --- | --- |
| ` + "`and`" + ` | Documented | no | — |

## Block names

| Name | Evidence status | Notes |
| --- | --- | --- |
| ` + "`for_next`" + ` | Observed in CALYPSO | — |
`

var otherWant = OtherNames{Path: "other-names.md", Names: []OtherName{
	{Name: Field{"foo", 9}, Kind: UndocumentedFunction, Group: "Undocumented functions", Status: NotTested},
	{Name: Field{"bar", 10}, Kind: UndocumentedFunction, Group: "Undocumented functions", Description: "Returns 1.", Status: Observed, Notes: "It ran once.", Outside: true},
	{Name: Field{"baz", 16}, Kind: BuiltInFunction, Group: "DMIS names", Status: NotTested},
	{Name: Field{"Qux", 17}, Kind: PreprocessorName, Group: "DMIS names", Status: NotTested, Notes: "See [baz](baz.md).", Outside: true},
	{Name: Field{"and", 23}, Kind: WordOperator, Group: "Word operators", Status: Documented, Outside: true},
	{Name: Field{"for_next", 29}, Kind: BlockName, Group: "Block names", Status: Observed},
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

// A row takes every label but Documented, which needs a file. DMIS names have no
// column for it.
func TestParseOtherNamesStatus(t *testing.T) {
	got, err := ParseOtherNames("other-names.md", strings.Replace(otherPage, "| Returns 1. | Observed in CALYPSO |", "| Returns 1. | Known from use |", 1))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []Status{NotTested, KnownFromUse, NotTested} {
		if got.Names[i].Status != want {
			t.Errorf("status of %s = %q, want %q", got.Names[i].Name.Text, got.Names[i].Status, want)
		}
	}
}

func TestParseOtherNamesRejects(t *testing.T) {
	const (
		foo  = "| `foo` | — | Not tested | — | — |"
		baz  = "| `baz` | — | — |"
		loop = "| `for_next` | Observed in CALYPSO | — |"
	)
	for _, tt := range []struct{ name, old, new, want string }{
		{"a malformed table", foo, "| `foo` |", "line 9: 1 cells, want 5"},
		{"a table in another section", "## DMIS names", "## Foo", `line 14: a table stands under "Foo", want one of "Undocumented functions", "DMIS names", "Word operators", "Block names"`},
		{"an unknown column", "| Callable | Notes |\n| --- | --- | --- |\n" + baz, "| Group | Notes |\n| --- | --- | --- |\n" + baz, `line 14: unknown column "Group"; want Name, Notes, and Description, Evidence status or Callable if need be`},
		{"a column given twice", "| Name | Evidence status | Notes |", "| Name | Notes | Notes |", `line 27: the column "Notes" is there twice`},
		{"a missing column", "| Name | Evidence status | Notes |", "| Name | Evidence status | Description |", `line 27: the column "Notes" is missing`},
		{"a name that is no code", foo, "| foo | — | — | — | — |", `line 9: Name: want one code span, got "foo"`},
		{"a name that is none", foo, "| `foo bar` | — | Not tested | — | — |", `line 9: "foo bar" is not a name`},
		{"empty notes", baz, "| `baz` | — |  |", "line 16: Notes: the cell is empty"},
		{"a description without a full stop", "Returns 1.", "Returns 1", `line 10: Description: want one sentence or —, got "Returns 1"`},
		{"a description of a function that is not tested", foo, "| `foo` | Foos. | Not tested | — | — |", "line 9: Description: a name that is not tested has none"},
		{"a word operator that is not tested", "| Documented | no |", "| Not tested | no |", `line 23: "and" is no function, so it cannot be "Not tested"`},
		{"an unknown status", "| Observed in CALYPSO | no |", "| Observed | no |", `line 10: Evidence status: want Documented, Observed in CALYPSO, Known from use or Not tested, got "Observed"`},
		{"a dash for a status", foo, "| `foo` | — | — | — | — |", `line 9: Evidence status: want Documented, Observed in CALYPSO, Known from use or Not tested, got "—"`},
		{"the old label", foo, "| `foo` | — | Neither label | — | — |", `line 9: Evidence status: want Documented, Observed in CALYPSO, Known from use or Not tested, got "Neither label"`},
		{"a documented function", foo, "| `foo` | — | Documented | — | — |", "line 9: the manual documents \"foo\", so it needs a file of its own"},
		{"a word operator without a status", "| Documented | no |", "| — | no |", `line 23: Evidence status: want Documented, Observed in CALYPSO, Known from use or Not tested, got "—"`},
		{"block names without the column", "| Name | Evidence status | Notes |\n| --- | --- | --- |\n" + loop, "| Name | Notes |\n| --- | --- |\n| `for_next` | — |", `line 29: "for_next" is no function, so it cannot be "Not tested"`},
		{"a block name without a status", loop, "| `for_next` | — | — |", `line 29: Evidence status: want Documented, Observed in CALYPSO, Known from use or Not tested, got "—"`},
		{"an unknown word under Callable", foo, "| `foo` | — | Not tested | yes | — |", `line 9: Callable: want no, DMIS preprocessor only or —, got "yes"`},
		{"a preprocessor name in another section", foo, "| `foo` | — | Not tested | DMIS preprocessor only | — |", `line 9: a name that only the DMIS preprocessor has stands under "DMIS names"`},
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
