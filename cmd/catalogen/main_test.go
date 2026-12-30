package main

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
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

// docs is a made-up docs folder, by the path of each file in it.
var docs = map[string]string{
	"reference/function-groups.md": `# Function groups

For GitHub.

<!-- The docs site shows the text from here to the first group. -->

An introduction.

## Operators

<sub>In the manual: “Logical operators”</sub>

See the [keywords](keywords.md).

## String Handling

## Conditions / Loops

## Not in the List

No group.

### Private
`,
	"reference/other-names.md": `# Names without a page

## Undocumented functions

| Name | Group | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- | --- |
| ` + "`unknownOne`" + ` | String Handling | — | — | — | See ` + "`val`" + `. |
| ` + "`lost`" + ` | Private | — | — | no | — |
| ` + "`ran`" + ` | Private | Did run. | Observed in CALYPSO | — | It ran once. |

## Word operators

| Name | Group | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| ` + "`or`" + ` | Operators | Observed in CALYPSO | no | — |
| ` + "`not`" + ` | Operators | Observed in CALYPSO | — | A note. |

## Block names

| Name | Group | Evidence status | Notes |
| --- | --- | --- | --- |
| ` + "`for_next`" + ` | Conditions / Loops | Documented | — |
`,
	"reference/functions/val.md": functionFile("val", "String Handling"),
	"reference/functions/asc.md": functionFile("asc", "Private"),
	"reference/functions/Big.md": functionFile("Big", "Private"),
	"reference/keywords.md":      readFile("../../docs/reference/keywords.md"),
	"reference/attributes.md": `# Attributes

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| ` + "`x` | `val`" + ` | X value. | “A section” (p. 1-87) | Documented | — |
`,
}

// unfinished are the functions of docs, whose files hold no more than a test needs.
var unfinished = []string{"Big", "asc", "val"}

// readFile returns the content of a file, with LF line ends on every system.
func readFile(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(normalizeEOL(content))
}

// A page of the repository joins the made-up docs with LF line ends, also in a
// checkout where Git writes CR LF: a test that turns the docs into CR LF would
// otherwise end the lines of that page in CR CR LF.
func TestReadFileOfAWindowsCheckout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.md")
	if err := os.WriteFile(path, []byte("# Keywords\r\n\r\nText.\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := readFile(path), "# Keywords\n\nText.\n"; got != want {
		t.Errorf("readFile = %q, want %q", got, want)
	}
}

// functionFile returns the file of a function that the manual documents.
func functionFile(name, group string) string {
	return "---\nname: " + name + "\ngroup: " + group + "\ndescription: Does it.\ncalls:\n  - " + name + "()\n" +
		"labels: [Documented]\nmanual: p. 1-64\nold_citation: “A section” (p. 1-64)\n---\n"
}

// writeDocs writes docs to a folder of its own, with the content of some files
// replaced. A file whose content is "" is left out.
func writeDocs(t *testing.T, replaced map[string]string) string {
	t.Helper()
	files := maps.Clone(docs)
	maps.Copy(files, replaced)
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if content == "" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// The linter's catalog tells block names from functions, and leaves out the
// names that no call reaches.
func TestCatalogRows(t *testing.T) {
	entries, outside := catalogRows([]vocabulary.Function{
		{Name: "abs", Kind: vocabulary.BuiltInFunction},
		{Name: "defineCFAttribute", Kind: vocabulary.UndocumentedFunction, Outside: true},
		{Name: "for_next", Kind: vocabulary.BlockName},
		{Name: "not", Kind: vocabulary.WordOperator},
		{Name: "or", Kind: vocabulary.WordOperator, Outside: true},
	})
	if want := []entry{{name: "abs"}, {name: "for_next", block: true}, {name: "not"}}; !slices.Equal(entries, want) {
		t.Errorf("entries = %v, want %v", entries, want)
	}
	if want := []string{"defineCFAttribute", "or"}; !slices.Equal(outside, want) {
		t.Errorf("outside = %v, want %v", outside, want)
	}
}

func TestReadPagesMissingPage(t *testing.T) {
	for _, page := range []string{"function-groups.md", "other-names.md", "keywords.md", "attributes.md"} {
		_, err := readPages(writeDocs(t, map[string]string{"reference/" + page: ""}), nil, unfinished)
		if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), page) {
			t.Errorf("without %s: err = %v", page, err)
		}
	}
}

// The generated lists that take names from the files about functions are sorted
// by name, in byte order, wherever the names stand.
func TestListsAreSortedByName(t *testing.T) {
	p, err := readPages(writeDocs(t, nil), nil, unfinished)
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
	// The groups of the site's list keep the order of the pages.
	siteFunctionData, _, _ := strings.Cut(render(renderSiteFunctions), `"groups": [`)
	documented := []string{"Big", "asc", "val"}
	for _, list := range []struct {
		name      string
		got, want []string
	}{
		{"the linter's catalog", names(catalog, `\{name: "(\w+)"`), []string{"Big", "asc", "for_next", "not", "ran", "unknownOne", "val"}},
		{"the names outside the tables", names(outside, `"(\w+)"`), []string{"lost", "or"}},
		{"the completion data", names(completionFunctions, `"name": "(\w+)"`), documented},
		{"the site's function data", names(siteFunctionData, `"name": "(\w+)"`), documented},
	} {
		if !slices.Equal(list.got, list.want) {
			t.Errorf("%s: got %v, want %v", list.name, list.got, list.want)
		}
	}
}
