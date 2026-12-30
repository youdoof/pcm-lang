package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRuleSectionWithoutEvidenceFails(t *testing.T) {
	doc := `# Guide

## Rules

### Example rule (error)

The rule says what it checks.
`
	failures := checkDocs("test.md", doc)
	if len(failures) != 1 {
		t.Fatalf("checkDocs() = %v, want exactly one failure", failures)
	}
	if !strings.Contains(failures[0], "declares no evidence") {
		t.Errorf("failure %q does not name the missing evidence", failures[0])
	}
}

func TestRuleSectionWithOneBoldLabelPasses(t *testing.T) {
	doc := "### Example rule (error)\n\n**Documented:** the manual says so.\n"
	if failures := checkDocs("test.md", doc); len(failures) != 0 {
		t.Errorf("checkDocs() = %v, want no failures", failures)
	}
}

func TestHeadingKinds(t *testing.T) {
	tests := []struct {
		heading string
		body    string
		want    int
	}{
		{"### Example rule (error)", "**Documented:** the manual says so.\n", 0},
		{"### Example rule (warning)", "**Documented:** the manual says so.\n", 0},
		{"### Example rule (advisory)", "whatever body\n", 1},
		{"### Example rule (note)", "whatever body\n", 1},
		// A flag parenthetical is not a rule section, so no evidence is required.
		{"### `--external-params` (`--external-params`)", "no evidence here\n", 0},
		{"### Advisory (external-params)", "no evidence here\n", 0},
		// A parenthetical that is not a bare kind word is not a rule section.
		{"### Case-twin names (case-insensitive)", "no evidence here\n", 0},
		{"### Rule with no parenthetical", "no evidence here\n", 0},
	}
	for _, test := range tests {
		failures := checkDocs("test.md", test.heading+"\n\n"+test.body)
		if len(failures) != test.want {
			t.Errorf("checkDocs(%q) = %v, want %d failures", test.heading, failures, test.want)
		}
	}
}

func TestTwoBoldLabelsFail(t *testing.T) {
	doc := "### Example rule (error)\n\n**Documented:** the manual says so.\n\n**Linter-only:** the repo does too.\n"
	failures := checkDocs("test.md", doc)
	if len(failures) != 1 {
		t.Fatalf("checkDocs() = %v, want exactly one failure", failures)
	}
	if !strings.Contains(failures[0], "declares 2 evidence labels") {
		t.Errorf("failure %q does not name the label count", failures[0])
	}
}

func TestUnverifiedClauseAlonePasses(t *testing.T) {
	doc := "### Example rule (warning)\n\nThe behavior is unverified (not verified on an installed 2021 build).\n"
	if failures := checkDocs("test.md", doc); len(failures) != 0 {
		t.Errorf("checkDocs() = %v, want no failures", failures)
	}
}

func TestClauseBesideBoldLabelIsNotASecondLabel(t *testing.T) {
	doc := "### Example rule (error)\n\n**Documented:** the manual says so. The outcome is unverified (not verified on an installed 2021 build).\n"
	if failures := checkDocs("test.md", doc); len(failures) != 0 {
		t.Errorf("checkDocs() = %v, want no failures", failures)
	}
}

// Each rule section is checked, also right after another, and to its end: a
// smaller heading does not end it, and a line of code is no heading.
func TestEverySectionIsReadToItsEnd(t *testing.T) {
	const bare, label = "Text.\n\n", "**Documented:** yes.\n\n"
	const small, code = "#### What CALYPSO does\n\n", "```sh\n## a comment\n```\n\n"
	tests := []struct {
		name string
		doc  string
		want []string
	}{
		{"three without a label", "### A (error)\n" + bare + "### B (error)\n" + bare + "### C (warning)\n" + bare, []string{":1:", ":4:", ":7:"}},
		{"a label below a smaller heading", "### A (error)\n" + bare + small + label, nil},
		{"a second label there", "### A (error)\n" + label + small + label, []string{":1:"}},
		{"a label below code", "### A (error)\n" + code + label, nil},
		{"a label of the next section", "### A (error)\n" + bare + "### Other\n" + label, []string{":1:"}},
	}
	for _, test := range tests {
		failures := checkDocs("test.md", test.doc)
		if len(failures) != len(test.want) {
			t.Errorf("%s: checkDocs() = %q, want %d failures", test.name, failures, len(test.want))
			continue
		}
		for i, line := range test.want {
			if !strings.HasPrefix(failures[i], "test.md"+line) {
				t.Errorf("%s: failure %q, want one at %s", test.name, failures[i], line)
			}
		}
	}
}

func TestNewLabelAndNewMarkerPass(t *testing.T) {
	const marker = "**Not verified:** the loop may run once.\n"
	tests := []struct {
		name, body string
		want       int
	}{
		{"Known from use", "**Known from use:** the loop ends.\n", 0},
		{"Known from use beside another label", "**Known from use:** the loop ends.\n\n**Documented:** so says the manual.\n", 1},
		{"a paragraph that is not verified", marker, 0},
		{"a bullet that is not verified", "- " + marker, 0},
		{"a statement that is not verified beside a label", "**Known from use:** the loop ends.\n\n- " + marker, 0},
		{"the marker inside a sentence", "What **Not verified:** means.\n", 1},
		{"the marker without its colon", "**Not verified** here.\n", 1},
	}
	for _, test := range tests {
		failures := checkDocs("test.md", "### Example rule (error)\n\n"+test.body)
		if len(failures) != test.want {
			t.Errorf("%s: checkDocs() = %v, want %d failures", test.name, failures, test.want)
		}
	}
}

func TestRealGuidePasses(t *testing.T) {
	guide := filepath.Join("..", "..", "docs", "lint.md")
	failures := checkDocs(guide, string(mustRead(t, guide)))
	if len(failures) != 0 {
		t.Errorf("the real guide fails its own shape check: %v", failures)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return data
}

// A Windows checkout may hold the guide with CRLF line endings; the shape
// check reads it like LF, failures included.
func TestCRLFDocsCheckReadsLikeLF(t *testing.T) {
	doc := "### Example rule (error)\n\nNo evidence.\n\n### Other rule (warning)\n\n**Documented:** yes.\n"
	lf := checkDocs("test.md", doc)
	crlf := checkDocs("test.md", strings.ReplaceAll(doc, "\n", "\r\n"))
	if len(lf) != 1 || !reflect.DeepEqual(crlf, lf) {
		t.Errorf("CRLF failures = %q, want %q (one failure)", crlf, lf)
	}
}
