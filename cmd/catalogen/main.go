// Command catalogen generates every file this repository derives from the
// vocabulary pages in docs/reference/ (the function files, function-groups.md,
// other-names.md, keywords.md and attributes.md), from the headings of the linter
// guide, docs/lint.md, from the other pages in docs/reference/, which say where
// each function is used, and from the shared colours in
// tools/highlight/palette.json. The variable outputs lists the files, one renderer
// each.
//
// It refuses to generate anything from a bad page: whatever
// vocabulary.ReadFunctionSet refuses, a malformed row, text in a function file
// that the docs site has no place for, or an attribute of a function that is not
// listed.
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

	"pcm-lang/internal/todo"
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
	functions   []vocabulary.Function // sorted by name
	groupsIntro string                // what function-groups.md says about all groups
	groups      []functionGroup       // in the order of function-groups.md
	keywords    vocabulary.Keywords
	attributes  []vocabulary.Attribute
	entries     []entry   // the rows of the linter's catalog
	outside     []string  // the names that no call reaches
	sections    []section // where the linter guide explains each check
	topics      []topicPage
	palette     highlight.Palette
}

// readPages reads the vocabulary pages in the folder docs and checks them, alone
// and together. It sorts the functions by name, so that only the groups depend on
// where a name stands. The functions in warned need a warning, and the files of
// those in unfinished need not be complete.
func readPages(docs string, warned, unfinished []string) (pages, error) {
	reference := filepath.Join(docs, "reference")
	var p pages
	var err error
	if p.keywords, err = vocabulary.ReadKeywords(filepath.Join(reference, "keywords.md")); err != nil {
		return pages{}, err
	}
	set, err := vocabulary.ReadFunctionSet(docs, p.keywords, warned, unfinished)
	if err != nil {
		return pages{}, err
	}
	for _, f := range set.Files {
		if err := checkParts(f, slices.Contains(unfinished, f.Name.Text)); err != nil {
			return pages{}, err
		}
	}
	p.functions = set.Functions()
	p.groupsIntro = set.Groups.Intro
	p.groups = listGroups(set.Groups, p.functions)
	slices.SortFunc(p.functions, func(a, b vocabulary.Function) int { return strings.Compare(a.Name, b.Name) })
	p.entries, p.outside = catalogRows(p.functions)
	attributes := filepath.Join(reference, "attributes.md")
	if p.attributes, err = vocabulary.ReadAttributes(attributes); err != nil {
		return pages{}, err
	}
	if err := checkAttributes(p.attributes, p.entries); err != nil {
		return pages{}, fmt.Errorf("%s: %w", attributes, err)
	}
	return p, nil
}

// generate returns the content of every output, by its path, from the pages
// of the repository at root.
func generate(root string) (map[string][]byte, error) {
	docs := filepath.Join(root, "docs")
	unfinished, err := todo.Read(root)
	if err != nil {
		return nil, err
	}
	p, err := readPages(docs, vocabulary.Warned, unfinished.Functions())
	if err != nil {
		return nil, err
	}
	if p.topics, err = readTopicPages(filepath.Join(docs, "reference")); err != nil {
		return nil, err
	}
	if p.sections, err = readGuide(filepath.Join(docs, "lint.md")); err != nil {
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
