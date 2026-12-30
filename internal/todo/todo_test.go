package todo

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeRepo writes a small repository with the list given, and returns its root.
func writeRepo(t *testing.T, list string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{
		Path:                                  list,
		"README.md":                           "",
		"docs/lint.md":                        "# Guide\n\n## Rules\n\n### `goto` (error)\n\n#### More\n",
		"docs/grammar.md":                     "",
		"docs/agents/gates.md":                "",
		"docs/evidence/lint.md":               "",
		"docs/reference/README.md":            "",
		"docs/reference/keywords.md":          "",
		"docs/reference/other-names.md":       "",
		"docs/reference/parameters.md":        "",
		"docs/reference/function-groups.md":   "",
		"docs/reference/functions/mod.md":     "",
		"docs/reference/functions/abs.md":     "",
		"site/content/about.md":               "",
		"site/content/guides/foo.md":          "",
		"site/content/guides/_content.gotmpl": "",
		"editors/vscode/README.md":            "",
		"editors/notepadpp/INSTALL.txt":       "",
		"lexers/pygments/README.md":           "",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestPages(t *testing.T) {
	got, err := Pages(writeRepo(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docs/lint.md", "docs/reference/function-groups.md", "docs/reference/functions/abs.md", "docs/reference/functions/mod.md",
		"docs/reference/parameters.md", "editors/notepadpp/INSTALL.txt", "editors/vscode/README.md",
		"lexers/pygments/README.md", "site/content/about.md", "site/content/guides/foo.md",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Pages = %q\nwant %q", got, want)
	}
}

func TestPagesOfNoRepository(t *testing.T) {
	if _, err := Pages(t.TempDir()); err == nil {
		t.Error("Pages of an empty folder returned no error")
	}
}

func TestRead(t *testing.T) {
	const text = "# A comment\n\ndocs/reference/functions/mod.md\ndocs/lint.md#goto-error\nsite/content/about.md\n"
	for ends, text := range map[string]string{"LF": text, "CR LF": strings.ReplaceAll(text, "\n", "\r\n")} {
		list, err := Read(writeRepo(t, text))
		if err != nil {
			t.Fatalf("%s: %v", ends, err)
		}
		for _, tt := range []struct {
			page, anchor string
			want         bool
		}{
			{"docs/reference/functions/mod.md", "", true},
			{"docs/reference/functions/mod.md", "notes", true}, // the whole page is on the list
			{"docs/reference/functions/abs.md", "", false},
			{"docs/lint.md", "goto-error", true},
			{"docs/lint.md", "rules", false},
			{"docs/lint.md", "", false}, // only a section of it is
		} {
			if got := list.Has(tt.page, tt.anchor); got != tt.want {
				t.Errorf("%s: Has(%q, %q) = %v", ends, tt.page, tt.anchor, got)
			}
		}
		if got := list.Functions(); !slices.Equal(got, []string{"mod"}) {
			t.Errorf("%s: Functions = %q, want mod alone", ends, got)
		}
	}
}

// Without the file every page is held to the rules.
func TestReadWithoutAList(t *testing.T) {
	root := writeRepo(t, "")
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(Path))); err != nil {
		t.Fatal(err)
	}
	list, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	if list.Has("site/content/about.md", "") || len(list.Functions()) > 0 {
		t.Error("a missing list names a page")
	}
}

func TestReadRejects(t *testing.T) {
	for _, tt := range []struct{ name, list, want string }{
		{"no such page", "# x\ndocs/reference/functions/foo.md", `line 2: there is no published page "docs/reference/functions/foo.md"`},
		{"a file that is no page of the site", "docs/reference/keywords.md", `line 1: there is no published page "docs/reference/keywords.md"`},
		{"no such section", "docs/lint.md#foo", `line 1: docs/lint.md has no heading of level 1 to 3 with the anchor "foo"`},
		{"a heading that is too small", "docs/lint.md#more", `line 1: docs/lint.md has no heading of level 1 to 3 with the anchor "more"`},
		{"no anchor", "docs/lint.md#", `line 1: docs/lint.md has no heading of level 1 to 3 with the anchor ""`},
		{"a page twice", "docs/lint.md\ndocs/lint.md", "line 2: docs/lint.md is there twice, first on line 1"},
		{"a section of a page that is there whole", "docs/lint.md#rules\ndocs/lint.md", "line 1: line 2 already covers docs/lint.md#rules"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(writeRepo(t, tt.list))
			if want := Path + ": " + tt.want; err == nil || err.Error() != want {
				t.Errorf("err = %v\nwant  %s", err, want)
			}
		})
	}
}
