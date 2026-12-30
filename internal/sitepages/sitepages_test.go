package sitepages

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// writeRepo writes a small repository and returns its root.
func writeRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{
		"README.md":                           "",
		"docs/lint.md":                        "",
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

func TestList(t *testing.T) {
	got, err := List(writeRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docs/lint.md", "docs/reference/function-groups.md", "docs/reference/functions/abs.md", "docs/reference/functions/mod.md",
		"docs/reference/parameters.md", "editors/notepadpp/INSTALL.txt", "editors/vscode/README.md",
		"lexers/pygments/README.md", "site/content/about.md", "site/content/guides/foo.md",
	}
	if !slices.Equal(got, want) {
		t.Errorf("List = %q\nwant %q", got, want)
	}
}

func TestListOfNoRepository(t *testing.T) {
	if _, err := List(t.TempDir()); err == nil {
		t.Error("List of an empty folder returned no error")
	}
}
