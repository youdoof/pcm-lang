// Command catalogen generates every file this repository derives from the
// vocabulary pages in docs/reference/ (builtins.md, keywords.md and
// attributes.md), from the headings of the linter guide, docs/lint.md, from
// the other pages in docs/reference/, which say where each function is used, and
// from the shared colours in tools/highlight/palette.json. The variable outputs
// lists the files, one renderer each.
//
// It refuses to generate anything from a bad page: a malformed row, a call form
// in another notation, a function with a manual citation but no Call or no
// Description, a name on both the functions page and the keywords page, or an
// attribute of a function the functions page does not list. It also refuses a
// file in docs/reference/functions/ that belongs to no function with a page on
// the docs site, or that the functions page does not link to.
//
// Usage, from the repository root:
//
//	go run ./cmd/catalogen
//
// `make generate` does the same.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// output is one generated file.
type output struct {
	path   string // from the repository root
	render func(pages) ([]byte, error)
}

// outputs is every generated file. A test fails when a committed one is stale.
var outputs = []output{
	{"internal/lint/catalog_gen.go", renderCatalog},
	{"editors/vscode/syntaxes/pcm.tmLanguage.json", renderGrammar},
	{"editors/vscode/src/guide-anchors.ts", renderGuideAnchors},
	{"editors/vscode/src/vocabulary.json", renderCompletion},
	{"editors/notepadpp/" + notepadppLight + ".xml", renderNotepadppLight},
	{"editors/notepadpp/" + notepadppDark + ".xml", renderNotepadppDark},
	{"editors/notepadpp/autoCompletion/" + notepadppLight + ".xml", renderNotepadppCompletion(notepadppLight)},
	{"editors/notepadpp/autoCompletion/" + notepadppDark + ".xml", renderNotepadppCompletion(notepadppDark)},
	{"lexers/pygments/src/pygments_pcm/_words.py", renderPygmentsWords},
	{"lexers/pygments/src/pygments_pcm/_colours.py", renderPygmentsColours},
	{"site/data/functions.json", renderSiteFunctions},
	{"site/data/themes.json", renderSiteThemes},
}

// pages is what the vocabulary pages, the linter guide and the palette say, read
// and checked.
type pages struct {
	functions  []vocabulary.Function // sorted by name
	groups     []functionGroup       // in page order
	keywords   vocabulary.Keywords
	attributes []vocabulary.Attribute
	entries    []entry   // the rows of the linter's catalog
	outside    []string  // the names listed outside the function tables
	sections   []section // where the linter guide explains each check
	topics     []topicPage
	palette    highlight.Palette
}

// checkFilled returns an error when a function the manual documents has no
// Call or no Description. The word operators and the block names are exempt:
// the keywords page describes them, or the words they are made of.
func checkFilled(f vocabulary.Function) error {
	if f.Citation == "" || f.Kind == vocabulary.BlockName || f.Kind == vocabulary.WordOperator {
		return nil
	}
	if f.Calls == nil {
		return fmt.Errorf("line %d: %q has a manual citation, so it needs a Call", f.Line, f.Name)
	}
	if f.Description == "" {
		return fmt.Errorf("line %d: %q has a manual citation, so it needs a Description", f.Line, f.Name)
	}
	return nil
}

// checkOverlap returns an error when the keywords page lists a name the
// functions page lists too. Only the word operators may be on both. Block
// names such as for_next never collide: the keywords page lists the words they
// are made of.
func checkOverlap(keywords vocabulary.Keywords, functions []vocabulary.Function) error {
	onKeywords := map[string]bool{}
	for _, word := range keywords.Words {
		onKeywords[word.Text] = true
	}
	for _, operator := range keywords.Operators {
		onKeywords[operator.Text] = true
	}
	for _, value := range keywords.Values {
		onKeywords[value.Text] = true
	}
	for _, f := range functions {
		if onKeywords[f.Name] && f.Kind != vocabulary.WordOperator {
			return fmt.Errorf("name %q is on both pages: list it on the keywords page or the functions page", f.Name)
		}
	}
	return nil
}

// readPages reads the three pages and checks them, alone and together. It sorts
// the functions by name, so that only the groups depend on where a row stands
// on the functions page.
func readPages(functionsPath, keywordsPath, attributesPath string) (pages, error) {
	var p pages
	var err error
	if p.functions, err = vocabulary.ReadFunctions(functionsPath); err != nil {
		return pages{}, err
	}
	if p.groups, err = readGroups(functionsPath); err != nil {
		return pages{}, err
	}
	slices.SortStableFunc(p.functions, func(a, b vocabulary.Function) int { return strings.Compare(a.Name, b.Name) })
	if p.entries, p.outside, err = catalogRows(p.functions); err != nil {
		return pages{}, fmt.Errorf("%s: %w", functionsPath, err)
	}
	if p.keywords, err = vocabulary.ReadKeywords(keywordsPath); err != nil {
		return pages{}, err
	}
	if err := checkOverlap(p.keywords, p.functions); err != nil {
		return pages{}, err
	}
	if p.attributes, err = vocabulary.ReadAttributes(attributesPath); err != nil {
		return pages{}, err
	}
	if err := checkAttributes(p.attributes, p.entries); err != nil {
		return pages{}, fmt.Errorf("%s: %w", attributesPath, err)
	}
	return p, nil
}

// generate returns the content of every output, by its path, from the pages
// of the repository at root.
func generate(root string) (map[string][]byte, error) {
	reference := filepath.Join(root, "docs", "reference")
	p, err := readPages(filepath.Join(reference, "builtins.md"), filepath.Join(reference, "keywords.md"), filepath.Join(reference, "attributes.md"))
	if err != nil {
		return nil, err
	}
	if err := checkFunctionFiles(filepath.Join(reference, "functions"), p.functions); err != nil {
		return nil, err
	}
	if p.topics, err = readTopicPages(reference); err != nil {
		return nil, err
	}
	if p.sections, err = readGuide(filepath.Join(root, "docs", "lint.md")); err != nil {
		return nil, err
	}
	colours, err := os.ReadFile(filepath.Join(root, "tools", "highlight", "palette.json"))
	if err != nil {
		return nil, err
	}
	if p.palette, err = highlight.Parse(colours); err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, out := range outputs {
		content, err := out.render(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", out.path, err)
		}
		files[out.path] = content
	}
	return files, nil
}

// generatedNote opens every JSON, XML and Python file generated from the
// vocabulary pages.
const generatedNote = "Generated by cmd/catalogen from docs/reference/. Do not edit: run make generate."

// encodeJSON returns the content of a generated JSON file.
func encodeJSON(value any) ([]byte, error) {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(value)
	return b.Bytes(), err
}

func main() {
	root := flag.String("root", ".", "the repository's root folder")
	flag.Parse()
	files, err := generate(*root)
	for path, content := range files {
		if err == nil {
			err = os.WriteFile(filepath.Join(*root, filepath.FromSlash(path)), content, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalogen:", err)
		os.Exit(1)
	}
}

// normalizeEOL turns CRLF line endings into LF. A Windows checkout with
// line-ending conversion gives the page and the generated file CRLF.
func normalizeEOL(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
