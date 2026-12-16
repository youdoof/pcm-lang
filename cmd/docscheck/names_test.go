package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A rule section with its name line and an example that prints the name.
const namedRule = "### First rule (error)\n\nCheck name: `first-rule`\n\nText.\n\n```text\nx\n```\n\n```text\njob:1: error: Bad. [first-rule]\n```\n"

func TestCheckNamesMatchTheTableOneToOne(t *testing.T) {
	tests := []struct {
		name  string
		doc   string
		table []string
		want  []string // substrings, one per expected failure
	}{
		{"named sections matching the table pass", namedRule, []string{"first-rule"}, nil},
		{"a rule section without a name line fails",
			"### Bare rule (warning)\n\nText.\n", nil,
			[]string{`rule section "Bare rule (warning)" has no check name line`}},
		{"a name line that does not follow a heading fails",
			namedRule + "More text.\n\nCheck name: `stray`\n", []string{"first-rule"},
			[]string{"check name line must come first under its heading"}},
		{"a name the table does not list fails",
			namedRule, nil,
			[]string{"check name `first-rule` is not in the check table"}},
		{"a table name with no guide section fails",
			namedRule, []string{"first-rule", "second-rule"},
			[]string{"check name `second-rule` has no guide section"}},
		{"a name used by two sections fails",
			namedRule + strings.Replace(namedRule, "First rule", "Other rule", 1), []string{"first-rule"},
			[]string{"check name `first-rule` names more than one section"}},
		{"a section whose examples never print its name fails",
			"### First rule (error)\n\nCheck name: `first-rule`\n\n```text\nx\n```\n\n```text\njob:1: error: Bad. [other-rule]\n```\n",
			[]string{"first-rule"},
			[]string{"no example in this section prints [first-rule]"}},
		{"a named section with no example pairs passes",
			"### First rule (error)\n\nCheck name: `first-rule`\n\nText only.\n", []string{"first-rule"}, nil},
		{"a name line under a non-rule heading counts toward the table",
			"## The advisory (`--flag`)\n\nCheck name: `the-advisory`\n", []string{"the-advisory"}, nil},
		{"CRLF reads like LF",
			strings.ReplaceAll(namedRule, "\n", "\r\n"), []string{"first-rule"}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := checkNames("test.md", test.doc, test.table)
			if len(got) != len(test.want) {
				t.Fatalf("checkNames() = %q, want %d failures matching %q", got, len(test.want), test.want)
			}
			for i, want := range test.want {
				if !strings.Contains(got[i], want) {
					t.Errorf("failure %q does not contain %q", got[i], want)
				}
			}
		})
	}
}

// TestRealGuideNamesMatchTheCheckTable runs the name gate over the shipped
// guide against the linter's own table.
func TestRealGuideNamesMatchTheCheckTable(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "lint.md"))
	if err != nil {
		t.Fatal(err)
	}
	if failures := checkNames("docs/lint.md", string(data), checkTable()); len(failures) != 0 {
		t.Errorf("checkNames(docs/lint.md) =\n%s", strings.Join(failures, "\n"))
	}
}
