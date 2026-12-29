package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// siteFunctions is what the docs site shows of the functions page. The layout
// in site/layouts/function/ and the shortcode functions-list.html read it.
type siteFunctions struct {
	Comment   string         `json:"information_for_contributors"`
	Functions []siteFunction `json:"functions"`
	Groups    []siteGroup    `json:"groups"` // the list of all functions, in its order
}

// siteGroup is a group of the list of all functions. A group with smaller
// groups below it has no names of its own.
type siteGroup struct {
	Name  string     `json:"name"`
	Level int        `json:"level"` // of its heading
	Text  string     `json:"text"`  // Markdown; its links are relative to docs/reference/
	Names []siteName `json:"names"`
}

// siteName is one name in the list of all functions.
type siteName struct {
	Name string `json:"name"`
	// The description of a function with a page of its own, the notes of any
	// other name. Markdown; its links are relative to docs/reference/.
	Text string `json:"text"`
	// Where the description of a name that a page describes comes from: the
	// "manual", the "run", or that "page" itself. The note of the badge says so.
	From   string            `json:"description_from"`
	Status vocabulary.Status `json:"status"`
	Page   string            `json:"page"` // the site's path of the page the name leads to, with an anchor if need be
}

// describedElsewhere is the page of the site that describes each kind of name
// that is no function.
var describedElsewhere = map[vocabulary.FunctionKind]string{
	vocabulary.WordOperator: "/reference/keywords#operators",
	vocabulary.BlockName:    "/reference/control-flow",
}

// siteFunction is one function that has a page of its own on the site.
type siteFunction struct {
	Name        string            `json:"name"`
	Calls       []string          `json:"calls"` // in the notation of the functions page
	Description string            `json:"description"`
	Group       string            `json:"group"`
	Citation    string            `json:"citation"`
	Status      vocabulary.Status `json:"status"`
	Notes       string            `json:"notes"` // Markdown; its links are relative to docs/reference/
	ReadMore    []siteSection     `json:"read_more"`
}

// hasSitePage reports whether a row of the functions page has a page of its
// own on the site: the manual or a run must vouch for it, and the keywords and
// control-flow pages describe the names that are no functions.
func hasSitePage(f vocabulary.Function) bool {
	return describedElsewhere[f.Kind] == "" && f.Status != vocabulary.NeitherLabel
}

// listedName returns what the list of all functions shows of a name.
func listedName(f vocabulary.Function) siteName {
	name := siteName{Name: f.Name, Text: f.Notes, Status: f.Status}
	switch {
	case describedElsewhere[f.Kind] != "":
		name.From, name.Page = "page", describedElsewhere[f.Kind]
	case hasSitePage(f):
		name.Text, name.From, name.Page = f.Description, "manual", "/reference/functions/"+f.Name
		if f.Citation == "" {
			name.From = "run"
		}
	}
	return name
}

// renderSiteFunctions returns the data of the site's function pages, sorted by
// name, and of its list of all functions.
func renderSiteFunctions(p pages) ([]byte, error) {
	data := siteFunctions{Comment: generatedNote}
	var names []string
	for _, f := range p.functions {
		if hasSitePage(f) {
			names = append(names, f.Name)
		}
	}
	sections := readMore(p.topics, names, p.attributes)
	for _, f := range p.functions {
		if hasSitePage(f) {
			data.Functions = append(data.Functions, siteFunction{
				Name:        f.Name,
				Calls:       append([]string{}, f.Calls...), // never nil, which JSON would write as null
				Description: f.Description,
				Group:       f.Section,
				Citation:    f.Citation,
				Status:      f.Status,
				Notes:       f.Notes,
				ReadMore:    append([]siteSection{}, sections[f.Name]...),
			})
		}
	}
	for _, g := range p.groups {
		names := []siteName{} // never nil, which JSON would write as null
		for _, f := range g.functions {
			names = append(names, listedName(f))
		}
		data.Groups = append(data.Groups, siteGroup{g.name, g.level, g.text, names})
	}
	return encodeJSON(data)
}

// functionFileParts are the parts a function's own file may hold, in the order
// the site shows them.
var functionFileParts = []string{"## Example", "## Behavior"}

// checkFunctionFiles checks the optional hand-written files at dir, one
// <function>.md for each function with something more to say. A file must name
// a function that has a page on the site, and hold a title and at least one of
// functionFileParts, because the page shows it below its generated parts. The
// function's name on the functions page must link to it, and to no file that
// does not exist. No folder means no files.
func checkFunctionFiles(dir string, functions []vocabulary.Function) error {
	files, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, file := range files {
		path := filepath.Join(dir, file.Name())
		name, ok := strings.CutSuffix(file.Name(), ".md")
		if !ok || file.IsDir() {
			return fmt.Errorf("%s: want <function>.md", path)
		}
		at := slices.IndexFunc(functions, func(f vocabulary.Function) bool { return f.Name == name })
		if at < 0 {
			return fmt.Errorf("%s: the functions page lists no function %q", path, name)
		}
		if !hasSitePage(functions[at]) {
			return fmt.Errorf("%s: %q has no page on the site: it is no function, or has no evidence", path, name)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := checkFunctionFile(string(normalizeEOL(content)), name); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if f := functions[at]; !f.OwnFile {
			return fmt.Errorf("%s: line %d of the functions page does not link to this file: write the name as [`%s`](functions/%s.md)", path, f.Line, name, name)
		}
	}
	for _, f := range functions {
		exists := slices.ContainsFunc(files, func(file os.DirEntry) bool { return file.Name() == f.Name+".md" })
		if f.OwnFile && !exists {
			return fmt.Errorf("line %d of the functions page: %q links to a file that does not exist in %s", f.Line, f.Name, dir)
		}
	}
	return nil
}

func checkFunctionFile(content, name string) error {
	title, _, _ := strings.Cut(content, "\n")
	if title != "# "+name {
		return fmt.Errorf("the file must start with %q", "# "+name)
	}
	// The first section is empty, and the second holds the title.
	sections := pageSections(content)[1:]
	for _, line := range sections[0].lines {
		if strings.TrimSpace(line.text) != "" {
			return fmt.Errorf("%q: the file holds only the parts %q", line.text, functionFileParts)
		}
	}
	next := 0
	for _, s := range sections[1:] {
		if s.level > 2 && next > 0 {
			continue // a smaller heading within a part
		}
		heading := strings.Repeat("#", s.level) + " " + s.heading
		part := slices.Index(functionFileParts, heading)
		if part < 0 {
			return fmt.Errorf("%q: the file holds only the parts %q", heading, functionFileParts)
		}
		if part < next {
			return fmt.Errorf("%q: each part stands once, in this order: %q", heading, functionFileParts)
		}
		next = part + 1
	}
	if next == 0 {
		return fmt.Errorf("the file has no part: want one of %q", functionFileParts)
	}
	return nil
}

// themesNote opens the theme file, which comes from the palette alone.
const themesNote = "Generated by cmd/catalogen from tools/highlight/palette.json. Do not edit: run make generate."

// siteThemes is the light and the dark theme that Shiki colours PCM with.
type siteThemes struct {
	Comment string      `json:"information_for_contributors"`
	Themes  []siteTheme `json:"themes"`
}

type siteTheme struct {
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	Foreground string          `json:"fg"`
	Background string          `json:"bg"`
	Settings   []siteThemeRule `json:"settings"`
}

type siteThemeRule struct {
	Scope    string         `json:"scope"`
	Settings siteThemeStyle `json:"settings"`
}

type siteThemeStyle struct {
	Foreground string `json:"foreground"`
	FontStyle  string `json:"fontStyle,omitempty"`
}

// renderSiteThemes returns the site's themes over the scopes of the VS Code
// grammar, in the colours of the shared palette.
func renderSiteThemes(p pages) ([]byte, error) {
	theme := func(mode string, colour func(highlight.Colours) string) siteTheme {
		t := siteTheme{
			Name:       "pcm-" + mode,
			Type:       mode,
			Foreground: colour(p.palette.Classes[highlight.Plain].Colours),
			Background: colour(p.palette.Background),
		}
		for _, class := range highlight.Classes() {
			scope, ok := scopes[class]
			if !ok {
				continue // plain text has no scope
			}
			// The second scope of an undocumented function is for the themes of VS Code.
			scope, _, _ = strings.Cut(scope, " ")
			style := siteThemeStyle{Foreground: colour(p.palette.Classes[class].Colours)}
			if p.palette.Classes[class].Underline {
				style.FontStyle = "underline"
			}
			t.Settings = append(t.Settings, siteThemeRule{scope, style})
		}
		return t
	}
	return encodeJSON(siteThemes{themesNote, []siteTheme{
		theme("light", func(c highlight.Colours) string { return c.Light }),
		theme("dark", func(c highlight.Colours) string { return c.Dark }),
	}})
}
