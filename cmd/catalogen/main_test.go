package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// The committed catalog must be exactly what the page generates: a page edit
// that is not regenerated, or a hand edit to the generated file, fails here.
func TestCommittedCatalogMatchesPage(t *testing.T) {
	want, err := generate("../../docs/reference/builtins.md")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../internal/lint/catalog_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalizeEOL(got), want) {
		t.Error("internal/lint/catalog_gen.go is stale: run go generate ./internal/lint")
	}
}

const header = "| Name | Category | Manual citation | Evidence status | Notes |\n| --- | --- | --- | --- | --- |\n"

func TestParsePage(t *testing.T) {
	page := "# Built-in functions\n\n## Counts\n\n| Group | Names |\n\n" +
		"## Mathematical functions\n\n" + header +
		"| `abs` | General math | — | Observed in CALYPSO | — |\n" +
		"| `sin` | Trigonometric | — | Documented | — |\n\n" +
		"## Measurement-specific and measurement plan-specific functions\n\n" + header +
		"| `defineCFAttribute` | Measurement plan | — | Neither label | — |\n\n" +
		"## Control-flow keywords\n\n" + header +
		"| `for_next` | Control flow | — | Documented | — |\n\n" +
		"## Logical operators without function-table rows\n\n" + header +
		"| `and` | Logical operator | — | Documented | — |\n"
	entries, outside, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	wantEntries := []entry{{"abs", "familyMath"}, {"sin", "familyMath"}, {"for_next", "familyControlFlow"}}
	if len(entries) != len(wantEntries) {
		t.Fatalf("entries = %v, want %v", entries, wantEntries)
	}
	for i := range entries {
		if entries[i] != wantEntries[i] {
			t.Errorf("entry %d = %v, want %v", i, entries[i], wantEntries[i])
		}
	}
	if strings.Join(outside, ",") != "defineCFAttribute,and" {
		t.Errorf("outside = %v, want [defineCFAttribute and]", outside)
	}
}

// A Windows checkout with line-ending conversion hands the page to the
// generator with CRLF endings; the page must parse the same as its LF form.
func TestParsePageAcceptsCRLF(t *testing.T) {
	page := "# Built-in functions\n\n## Counts\n\n| Group | Names |\n\n" +
		"## Mathematical functions\n\n" + header +
		"| `abs` | General math | — | Observed in CALYPSO | — |\n\n" +
		"## Measurement-specific and measurement plan-specific functions\n\n" + header +
		"| `defineCFAttribute` | Measurement plan | — | Neither label | — |\n\n" +
		"## Control-flow keywords\n\n" + header +
		"| `for_next` | Control flow | — | Documented | — |\n\n" +
		"## Logical operators without function-table rows\n\n" + header +
		"| `and` | Logical operator | — | Documented | — |\n"
	lf, _, err := parsePage(page)
	if err != nil {
		t.Fatal(err)
	}
	crlf, _, err := parsePage(strings.ReplaceAll(page, "\n", "\r\n"))
	if err != nil {
		t.Fatalf("CRLF page: %v", err)
	}
	if len(crlf) != len(lf) || len(lf) != 2 || crlf[0] != lf[0] || crlf[1] != lf[1] {
		t.Fatalf("CRLF entries = %v, want %v", crlf, lf)
	}
}

func TestParsePageRejects(t *testing.T) {
	math := "## Mathematical functions\n\n" + header
	cf := "## Measurement-specific and measurement plan-specific functions\n\n" + header +
		"| `defineCFAttribute` | Measurement plan | — | Neither label | — |\n"
	tests := []struct {
		name string
		page string
		want string
	}{
		{"an unknown section", cf + "## Quantum functions\n\n" + header + "| `qbit` | Q | — | — | — |\n",
			`section "Quantum functions" maps to no family`},
		{"a row before any section", "| `abs` | General math | — | — | — |\n" + cf,
			`name "abs" sits in section "", which maps to no family`},
		{"a row in a prose section", "## Counts\n\n| `abs` | x |\n" + cf,
			`name "abs" sits in section "Counts", which maps to no family`},
		{"a name listed twice", cf + math + "| `abs` | x | — | — | — |\n| `abs` | x | — | — | — |\n",
			`name "abs" is listed twice`},
		{"an outside-the-tables row the page lost", math + "| `abs` | x | — | — | — |\n",
			`name "defineCFAttribute" is marked outside the tables but the page does not list it`},
	}
	for _, tt := range tests {
		_, _, err := parsePage(tt.page)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tt.name, err, tt.want)
		}
	}
}

func TestGenerateMissingPage(t *testing.T) {
	if _, err := generate("no-such-page.md"); err == nil {
		t.Error("generate on a missing page returned no error")
	}
}
