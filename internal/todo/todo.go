// Package todo reads the list of published pages that are still to be rewritten,
// tools/ratchet/pages-to-do.txt. A page that is not on it is held to all the
// rules for a rewritten page. The list is temporary: it goes with the last page.
package todo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"pcm-lang/internal/markdown"
)

// Path is where the list stands in the repository. The comment at its top
// describes it.
const Path = "tools/ratchet/pages-to-do.txt"

const functionFolder = "docs/reference/functions/"

// pageGlobs match the files that readers of the docs site see, besides the
// pages in site/content.
var pageGlobs = []string{
	"docs/*.md", "docs/reference/*.md", functionFolder + "*.md",
	"editors/vscode/README.md", "editors/notepadpp/INSTALL.txt", "lexers/pygments/README.md",
}

// notPages are the matches that only GitHub shows. They are for contributors,
// and the grammar keeps its proof in place.
var notPages = []string{
	"docs/grammar.md", "docs/reference/README.md", "docs/reference/keywords.md", "docs/reference/other-names.md",
}

// Pages returns the published pages of the repository at root, sorted, as paths
// from the root with slashes.
func Pages(root string) ([]string, error) {
	var pages []string
	files := os.DirFS(root)
	for _, glob := range pageGlobs {
		matches, err := fs.Glob(files, glob)
		if err != nil {
			return nil, err
		}
		for _, page := range matches {
			if !slices.Contains(notPages, page) {
				pages = append(pages, page)
			}
		}
	}
	err := fs.WalkDir(files, "site/content", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path.Ext(name) == ".md" {
			pages = append(pages, name)
		}
		return err
	})
	slices.Sort(pages)
	return pages, err
}

// List holds the entries of the list, each with its line.
type List map[string]int

// Has reports whether a section of a page is still to be rewritten: the list
// names the section or the whole page. Without an anchor it reports whether the
// whole page is.
func (l List) Has(page, anchor string) bool {
	return l[page] > 0 || anchor != "" && l[page+"#"+anchor] > 0
}

// Functions returns the functions whose files are on the list, sorted.
func (l List) Functions() []string {
	var names []string
	for entry := range l {
		if file, ok := strings.CutPrefix(entry, functionFolder); ok {
			names = append(names, strings.TrimSuffix(file, ".md"))
		}
	}
	slices.Sort(names)
	return names
}

// Entries returns the entries in the text of a list, in its order, and the line
// of each. An empty line and one that starts with # hold none.
func Entries(text string) (entries []string, lines []int) {
	for i, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			entries, lines = append(entries, line), append(lines, i+1)
		}
	}
	return entries, lines
}

// Read reads the list of the repository at root. It refuses an entry that names
// no page or no section, because a misspelled one hides that nothing is exempt.
// Without the file the list is empty.
func Read(root string) (List, error) {
	text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(Path)))
	if errors.Is(err, fs.ErrNotExist) {
		return List{}, nil
	}
	if err != nil {
		return nil, err
	}
	pages, err := Pages(root)
	if err != nil {
		return nil, err
	}
	list := List{}
	entries, lines := Entries(string(text))
	refuse := func(line int, format string, args ...any) error {
		return fmt.Errorf("%s: line %d: %w", Path, line, fmt.Errorf(format, args...))
	}
	for i, entry := range entries {
		page, anchor, section := strings.Cut(entry, "#")
		switch {
		case list[entry] > 0:
			return nil, refuse(lines[i], "%s is there twice, first on line %d", entry, list[entry])
		case !slices.Contains(pages, page):
			return nil, refuse(lines[i], "there is no published page %q", page)
		case section:
			content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(page)))
			if err != nil {
				return nil, err
			}
			if anchor == "" || !slices.ContainsFunc(markdown.Units(string(content)), func(u markdown.Unit) bool { return u.Anchor == anchor }) {
				return nil, refuse(lines[i], "%s has no heading of level 1 to 3 with the anchor %q", page, anchor)
			}
		}
		list[entry] = lines[i]
	}
	for i, entry := range entries {
		if page, _, section := strings.Cut(entry, "#"); section && list[page] > 0 {
			return nil, refuse(lines[i], "line %d already covers %s", list[page], entry)
		}
	}
	return list, nil
}
