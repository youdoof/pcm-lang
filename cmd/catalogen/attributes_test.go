package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// The attributes page says which functions a name belongs to, so each must be
// a function the functions page lists.
func TestCheckAttributes(t *testing.T) {
	entries := []entry{{"getActual", "familyMeasurement"}, {"getProbe", "familyCMM"}}
	diameter := vocabulary.Attribute{Name: "diameter", Functions: []string{"getActual", "getProbe"}}
	if err := checkAttributes([]vocabulary.Attribute{diameter}, entries); err != nil {
		t.Errorf("listed functions: %v", err)
	}
	x := vocabulary.Attribute{Name: "x", Functions: []string{"getActual", "getActualPoint"}}
	want := `attribute "x" names function "getActualPoint", which the functions page does not list`
	if err := checkAttributes([]vocabulary.Attribute{diameter, x}, entries); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// readPages must read the attributes page, so a bad page stops the generator.
func TestReadPagesChecksAttributes(t *testing.T) {
	page, err := os.ReadFile("../../docs/reference/attributes.md")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, old, new, want string }{
		{"a malformed row", "| `diameter` |", "| diameter |", "Attribute: want one code span"},
		{"an unknown function", "| `getProbe` |", "| `getProbes` |", `names function "getProbes"`},
	}
	for _, tt := range tests {
		if !strings.Contains(string(page), tt.old) {
			t.Errorf("%s: the page lost %q", tt.name, tt.old)
			continue
		}
		path := filepath.Join(t.TempDir(), "attributes.md")
		if err := os.WriteFile(path, []byte(strings.Replace(string(page), tt.old, tt.new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := readPages("../../docs/reference/builtins.md", "../../docs/reference/keywords.md", path)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}
