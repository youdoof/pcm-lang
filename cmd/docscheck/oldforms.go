package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Nowhere may the old label, the old clause for a statement that nothing backs,
// or an old field of a function file come back, not even in a file that only
// GitHub shows.

// The forms that are gone, and what to write instead.
var oldForms = []struct {
	re      *regexp.Regexp
	message string
}{
	{regexp.MustCompile(`(?i)\(not verified on an installed 2021 build\)`), "the old clause %q: start the statement with **Not verified:** instead"},
	{regexp.MustCompile(`\bNeither label\b`), "the old label %q: write Not tested instead"},
	{regexp.MustCompile(`\bold_(?:notes|citation)\b`), "the old field %q of a function file: write ## Notes, or the field manual"},
}

// oldFormFolders are where checkOldForms looks, besides the files at the root.
var oldFormFolders = []string{".github", "docs", "editors", "examples", "lexers", "site", "tools"}

// grammarPage keeps its proof in place, and so its text with the old clause.
const grammarPage = "docs/grammar.md"

// checkOldForms returns a failure for each old form in a Markdown or text file of
// the repository at root, but for grammarPage.
func checkOldForms(root string) (failures []string, err error) {
	files := os.DirFS(root)
	check := func(name string) error {
		if ext := path.Ext(name); ext != ".md" && ext != ".txt" || name == grammarPage {
			return nil
		}
		text, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(text), "\n") {
			for _, form := range oldForms {
				if found := form.re.FindString(line); found != "" {
					failures = append(failures, fmt.Sprintf("%s:%d: ", name, i+1)+fmt.Sprintf(form.message, found))
				}
			}
		}
		return nil
	}
	top, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	for _, entry := range top {
		switch {
		case !entry.IsDir():
			err = check(entry.Name())
		case slices.Contains(oldFormFolders, entry.Name()):
			err = fs.WalkDir(files, entry.Name(), func(name string, entry fs.DirEntry, err error) error {
				switch {
				case err != nil:
					return err
				case !entry.IsDir():
					return check(name)
				case slices.Contains([]string{"node_modules", ".venv", "public"}, entry.Name()):
					return fs.SkipDir // packages, and the built site
				}
				return nil
			})
		}
		if err != nil {
			return nil, err
		}
	}
	return failures, nil
}
