// Package sitepages knows which files of the repository are pages of the docs
// site. Each of them is held to the rules of evidence in cmd/docscheck/pages.go.
package sitepages

import (
	"io/fs"
	"os"
	"path"
	"slices"
)

// pageGlobs match the files that readers of the docs site see, besides the
// pages in site/content.
var pageGlobs = []string{
	"docs/*.md", "docs/reference/*.md", "docs/reference/functions/*.md",
	"editors/vscode/README.md", "editors/notepadpp/INSTALL.txt", "lexers/pygments/README.md",
}

// notPages are the matches that only GitHub shows. They are for contributors,
// and the grammar keeps its proof in place.
var notPages = []string{
	"docs/grammar.md", "docs/reference/README.md", "docs/reference/keywords.md", "docs/reference/other-names.md",
}

// List returns the published pages of the repository at root, sorted, as paths
// from the root with slashes.
func List(root string) ([]string, error) {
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
