package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// Every committed output must be exactly what the pages generate: a page edit
// that is not regenerated, or a hand edit to a generated file, fails here.
func TestCommittedOutputsMatchThePages(t *testing.T) {
	files, err := generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		got, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Error(err)
		} else if !bytes.Equal(normalizeEOL(got), want) {
			t.Errorf("%s is stale: run make generate", path)
		}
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
		"## Mathematical Functions\n\n" + header +
		row("abs") +
		row("sin") + "\n" +
		"## Measurement Functions\n\n" + header +
		row("defineCFAttribute") + "\n" +
		"## Conditions / Loops\n\n" + header +
		row("for_next") + "\n" +
		"## Operators\n\n" + header +
		row("and") + row("not") + row("or")
	entries, outside, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	wantEntries := []entry{{"abs", "familyMath"}, {"sin", "familyMath"}, {"for_next", "familyControlFlow"}, {"not", "familyOperator"}}
	if len(entries) != len(wantEntries) {
		t.Fatalf("entries = %v, want %v", entries, wantEntries)
	}
	for i := range entries {
		if entries[i] != wantEntries[i] {
			t.Errorf("entry %d = %v, want %v", i, entries[i], wantEntries[i])
		}
	}
	if strings.Join(outside, ",") != "defineCFAttribute,and,or" {
		t.Errorf("outside = %v, want [defineCFAttribute and or]", outside)
	}
}

// The keywords page describes the word operators and the statement words that
// the block names are made of, so their rows here stay empty.
func TestParsePageExemptsKeywordNames(t *testing.T) {
	page := "## Measurement Functions\n\n" + header + row("defineCFAttribute") + "\n" +
		"## Conditions / Loops\n\n" + header + citedRow("for_next", "—", "—") + "\n" +
		"## Operators\n\n" + header + citedRow("and", "—", "—") + citedRow("not", "—", "—") + citedRow("or", "—", "—")
	if _, _, err := parsePage(page); err != nil {
		t.Error(err)
	}
}

// A Windows checkout with line-ending conversion hands the page to the
// generator with CRLF endings; the page must parse the same as its LF form.
func TestParsePageAcceptsCRLF(t *testing.T) {
	page := "# Built-in functions\n\n## Counts\n\n| Group | Names |\n| --- | --- |\n\n" +
		"## Mathematical Functions\n\n" + header +
		row("abs") + "\n" +
		"## Measurement Functions\n\n" + header +
		row("defineCFAttribute") + "\n" +
		"## Conditions / Loops\n\n" + header +
		row("for_next") + "\n" +
		"## Operators\n\n" + header +
		row("and") + row("not") + row("or")
	lf, _, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	crlf, _, err := parsePage(strings.ReplaceAll(page, "\n", "\r\n"))
	if err != nil {
		t.Fatalf("CRLF page: %v", err)
	}
	if len(crlf) != len(lf) || len(lf) != 3 || !slices.Equal(crlf, lf) {
		t.Fatalf("CRLF entries = %v, want %v", crlf, lf)
	}
}

func TestParsePageRejects(t *testing.T) {
	math := "## Mathematical Functions\n\n" + header
	cf := "## Measurement Functions\n\n" + header +
		row("defineCFAttribute") + row("and") + row("or")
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
		{"an outside-the-tables row the page lost", math + row("abs") + row("and") + row("or"),
			`name "defineCFAttribute" is marked outside the tables but the page does not list it`},
		{"a malformed call", cf + "\n" + math + strings.Replace(row("abs"), "| — |", "| `abs(a;b)` |", 1),
			`line 13: Call: "a;b" is not a parameter`},
		{"a cited function without a call", cf + "\n" + math + citedRow("abs", "—", "Absolute value of a number."),
			`line 13: "abs" has a manual citation, so it needs a Call`},
		{"a cited function without a description", cf + "\n" + math + citedRow("abs", "`abs(value)`", "—"),
			`line 13: "abs" has a manual citation, so it needs a Description`},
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

func TestReadPagesMissingPage(t *testing.T) {
	const builtins, keywords, attributes = "../../docs/reference/builtins.md", "../../docs/reference/keywords.md", "../../docs/reference/attributes.md"
	if _, err := readPages("no-such-page.md", keywords, attributes); err == nil {
		t.Error("readPages with no functions page returned no error")
	}
	if _, err := readPages(builtins, "no-such-page.md", attributes); err == nil {
		t.Error("readPages with no keywords page returned no error")
	}
	if _, err := readPages(builtins, keywords, "no-such-page.md"); err == nil {
		t.Error("readPages with no attributes page returned no error")
	}
}

// The generated lists that take names from the functions page are sorted by
// name, in byte order, wherever the rows stand on the page.
func TestListsAreSortedByName(t *testing.T) {
	page := "## String Handling\n\n" + header +
		citedRow("val", "`val(text)`", "Number in a text.") +
		citedRow("asc", "`asc(text)`", "Code of a character.") + "\n" +
		"## Operators\n\n" + header +
		row("or") + row("not") + row("and") + "\n" +
		"## Measurement Functions\n\n" + header +
		citedRow("measure", "`measure()`", "Measured value.") +
		row("defineCFAttribute") +
		citedRow("getactual", "`getactual()`", "One value.") +
		citedRow("getActual", "`getActual()`", "Another value.")
	attributesPage := "| Attribute | Functions | Description | Manual citation | Evidence status | Notes |\n| --- | --- | --- | --- | --- | --- |\n" +
		"| `x` | `measure` | X value. | “A section” (p. 1-87) | Documented | — |\n"
	dir := t.TempDir()
	functions, attributes := filepath.Join(dir, "builtins.md"), filepath.Join(dir, "attributes.md")
	for path, content := range map[string]string{functions: page, attributes: attributesPage} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := readPages(functions, "../../docs/reference/keywords.md", attributes)
	if err != nil {
		t.Fatal(err)
	}

	render := func(render func(pages) ([]byte, error)) string {
		t.Helper()
		content, err := render(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	names := func(content, pattern string) []string {
		var names []string
		for _, match := range regexp.MustCompile(pattern).FindAllStringSubmatch(content, -1) {
			names = append(names, match[1])
		}
		return names
	}
	catalog, outside, _ := strings.Cut(render(renderCatalog), "var builtinOutsideTables")
	_, completionFunctions, _ := strings.Cut(render(renderCompletion), `"functions": [`)
	completionFunctions, _, _ = strings.Cut(completionFunctions, `"attributes": [`)
	// The groups of the site's list keep the page's order.
	siteFunctionData, _, _ := strings.Cut(render(renderSiteFunctions), `"groups": [`)
	documented := []string{"asc", "getActual", "getactual", "measure", "val"}
	for _, list := range []struct {
		name      string
		got, want []string
	}{
		{"the linter's catalog", names(catalog, `\{"(\w+)", `), []string{"asc", "getActual", "getactual", "measure", "not", "val"}},
		{"the names outside the tables", names(outside, `"(\w+)"`), []string{"and", "defineCFAttribute", "or"}},
		{"the completion data", names(completionFunctions, `"name": "(\w+)"`), documented},
		{"the site's function data", names(siteFunctionData, `"name": "(\w+)"`), documented},
	} {
		if !slices.Equal(list.got, list.want) {
			t.Errorf("%s: got %v, want %v", list.name, list.got, list.want)
		}
	}
}
