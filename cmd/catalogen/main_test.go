package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// The committed catalog must be exactly what the page generates: a page edit
// that is not regenerated, or a hand edit to the generated file, fails here.
func TestCommittedCatalogMatchesPage(t *testing.T) {
	want, err := generate("../../docs/reference/builtins.md", "../../docs/reference/keywords.md", "../../docs/reference/attributes.md")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../internal/lint/catalog_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalizeEOL(got), want) {
		t.Error("internal/lint/catalog_gen.go is stale: run go generate ./internal/lint")
	}
}

// parsePage returns what catalogRows makes of a page.
func parsePage(page string) ([]entry, []string, error) {
	functions, err := vocabulary.ParseFunctions(page)
	if err != nil {
		return nil, nil, err
	}
	return catalogRows(functions)
}

const header = "| Name | Call | Description | Category | Manual citation | Evidence status | Notes |\n| --- | --- | --- | --- | --- | --- | --- |\n"

// row returns a table row for a name the page says nothing else about.
func row(name string) string {
	return "| `" + name + "` | — | — | A category | — | Neither label | — |\n"
}

// citedRow returns a table row for a name the manual documents.
func citedRow(name, call, description string) string {
	return "| `" + name + "` | " + call + " | " + description + " | A category | “A section” (p. 1-64) | Documented | — |\n"
}

func TestParsePage(t *testing.T) {
	page := "# Built-in functions\n\n## Counts\n\n| Group | Names |\n| --- | --- |\n\n" +
		"## Mathematical functions\n\n" + header +
		row("abs") +
		row("sin") + "\n" +
		"## Measurement-specific and measurement plan-specific functions\n\n" + header +
		row("defineCFAttribute") + "\n" +
		"## Control-flow keywords\n\n" + header +
		row("for_next") + "\n" +
		"## Logical operators without function-table rows\n\n" + header +
		row("and")
	entries, outside, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	wantEntries := []entry{{"abs", "familyMath"}, {"sin", "familyMath"}, {"for_next", "familyControlFlow"}}
	if len(entries) != len(wantEntries) {
		t.Fatalf("entries = %v, want %v", entries, wantEntries)
	}
	for i := range entries {
		if entries[i] != wantEntries[i] {
			t.Errorf("entry %d = %v, want %v", i, entries[i], wantEntries[i])
		}
	}
	if strings.Join(outside, ",") != "defineCFAttribute,and" {
		t.Errorf("outside = %v, want [defineCFAttribute and]", outside)
	}
}

// The keywords page describes the word operators and the statement words that
// the block names are made of, so their rows here stay empty.
func TestParsePageExemptsKeywordNames(t *testing.T) {
	page := "## Mathematical functions\n\n" + header + citedRow("not", "—", "—") + "\n" +
		"## Measurement-specific and measurement plan-specific functions\n\n" + header + row("defineCFAttribute") + "\n" +
		"## Control-flow keywords\n\n" + header + citedRow("for_next", "—", "—") + "\n" +
		"## Logical operators without function-table rows\n\n" + header + citedRow("and", "—", "—") + citedRow("or", "—", "—")
	if _, _, err := parsePage(page); err != nil {
		t.Error(err)
	}
}

// A Windows checkout with line-ending conversion hands the page to the
// generator with CRLF endings; the page must parse the same as its LF form.
func TestParsePageAcceptsCRLF(t *testing.T) {
	page := "# Built-in functions\n\n## Counts\n\n| Group | Names |\n| --- | --- |\n\n" +
		"## Mathematical functions\n\n" + header +
		row("abs") + "\n" +
		"## Measurement-specific and measurement plan-specific functions\n\n" + header +
		row("defineCFAttribute") + "\n" +
		"## Control-flow keywords\n\n" + header +
		row("for_next") + "\n" +
		"## Logical operators without function-table rows\n\n" + header +
		row("and")
	lf, _, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	crlf, _, err := parsePage(strings.ReplaceAll(page, "\n", "\r\n"))
	if err != nil {
		t.Fatalf("CRLF page: %v", err)
	}
	if len(crlf) != len(lf) || len(lf) != 2 || crlf[0] != lf[0] || crlf[1] != lf[1] {
		t.Fatalf("CRLF entries = %v, want %v", crlf, lf)
	}
}

func TestParsePageRejects(t *testing.T) {
	math := "## Mathematical functions\n\n" + header
	cf := "## Measurement-specific and measurement plan-specific functions\n\n" + header +
		row("defineCFAttribute")
	tests := []struct {
		name string
		page string
		want string
	}{
		{"an unknown section", cf + "\n## Quantum functions\n\n" + header + row("qbit"),
			`name "qbit" sits in section "Quantum functions", which maps to no family`},
		{"a row before any section", header + row("abs") + "\n" + cf,
			`name "abs" sits in section "", which maps to no family`},
		{"a row in a prose section", "## Counts\n\n" + header + row("abs") + "\n" + cf,
			`name "abs" sits in section "Counts", which maps to no family`},
		{"a name listed twice", cf + "\n" + math + row("abs") + row("abs"),
			`name "abs" is listed twice`},
		{"an outside-the-tables row the page lost", math + row("abs"),
			`name "defineCFAttribute" is marked outside the tables but the page does not list it`},
		{"a malformed call", cf + "\n" + math + strings.Replace(row("abs"), "| — |", "| `abs(a;b)` |", 1),
			`line 11: Call: "a;b" is not a parameter`},
		{"a cited function without a call", cf + "\n" + math + citedRow("abs", "—", "Absolute value of a number."),
			`line 11: "abs" has a manual citation, so it needs a Call`},
		{"a cited function without a description", cf + "\n" + math + citedRow("abs", "`abs(value)`", "—"),
			`line 11: "abs" has a manual citation, so it needs a Description`},
	}
	for _, tt := range tests {
		_, _, err := parsePage(tt.page)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}

// A name has one home. The word operators are the exception: the keywords page
// owns them, and the functions page records what the build's tables hold.
func TestCheckOverlap(t *testing.T) {
	keywords := vocabulary.Keywords{
		Words:     []vocabulary.Word{{Text: "for", Block: "for"}, {Text: "to", Block: "for"}},
		Operators: []vocabulary.Operator{{Text: "**"}, {Text: "and"}, {Text: "or"}, {Text: "not"}},
		Values:    []vocabulary.Value{{Text: "pi"}},
	}
	tests := []struct {
		name      string
		functions []vocabulary.Function
		want      string
	}{
		{"the agreed names", []vocabulary.Function{
			{Name: "and", Kind: vocabulary.WordOperator}, {Name: "or", Kind: vocabulary.WordOperator}, {Name: "not", Kind: vocabulary.WordOperator},
			{Name: "for_next", Kind: vocabulary.BlockName}, {Name: "error", Kind: vocabulary.PreprocessorName},
		}, ""},
		{"a statement word", []vocabulary.Function{{Name: "for", Kind: vocabulary.BlockName}}, `name "for" is on both pages`},
		{"a built-in value", []vocabulary.Function{{Name: "pi", Kind: vocabulary.BuiltInFunction}}, `name "pi" is on both pages`},
		{"a name outside the tables", []vocabulary.Function{{Name: "to", Kind: vocabulary.PreprocessorName}}, `name "to" is on both pages`},
	}
	for _, tt := range tests {
		err := checkOverlap(keywords, tt.functions)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}

func TestGenerateMissingPage(t *testing.T) {
	const builtins, keywords, attributes = "../../docs/reference/builtins.md", "../../docs/reference/keywords.md", "../../docs/reference/attributes.md"
	if _, err := generate("no-such-page.md", keywords, attributes); err == nil {
		t.Error("generate with no functions page returned no error")
	}
	if _, err := generate(builtins, "no-such-page.md", attributes); err == nil {
		t.Error("generate with no keywords page returned no error")
	}
	if _, err := generate(builtins, keywords, "no-such-page.md"); err == nil {
		t.Error("generate with no attributes page returned no error")
	}
}
