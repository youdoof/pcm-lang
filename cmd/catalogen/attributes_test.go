package main

import (
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// The attributes page says which functions a name belongs to, so each must be
// a function that docs/reference/ lists.
func TestCheckAttributes(t *testing.T) {
	entries := []entry{{name: "getActual"}, {name: "getProbe"}}
	diameter := vocabulary.Attribute{Name: "diameter", Functions: []string{"getActual", "getProbe"}}
	if err := checkAttributes([]vocabulary.Attribute{diameter}, entries); err != nil {
		t.Errorf("listed functions: %v", err)
	}
	x := vocabulary.Attribute{Name: "x", Functions: []string{"getActual", "getActualPoint"}}
	want := `attribute "x" names function "getActualPoint", which docs/reference/ does not list`
	if err := checkAttributes([]vocabulary.Attribute{diameter, x}, entries); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// readPages must read the attributes page, so a bad page stops the generator.
func TestReadPagesChecksAttributes(t *testing.T) {
	const file = "reference/attributes.md"
	tests := []struct{ name, old, new, want string }{
		{"a malformed row", "| `x` |", "| x |", "Attribute: want one code span"},
		{"an unknown function", "| `val` |", "| `vals` |", `names function "vals"`},
	}
	for _, tt := range tests {
		if !strings.Contains(docs[file], tt.old) {
			t.Errorf("%s: the page lost %q", tt.name, tt.old)
			continue
		}
		_, err := readPages(writeDocs(t, map[string]string{file: strings.Replace(docs[file], tt.old, tt.new, 1)}), nil, unfinished)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}
