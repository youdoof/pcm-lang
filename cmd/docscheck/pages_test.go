package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// site is a small repository in which every page keeps the rules.
var site = map[string]string{
	"docs/lint.md": "# Guide\n\nThe records are in [the evidence file](evidence/lint.md).\n\n## Rules\n\n### One (error)\n\n" +
		"**Observed in CALYPSO:** It stops.\n\n- Here too ([record](/docs/evidence/lint.md#what-was-seen)).\n\n### Two (error)\n\n**Documented:** Yes.\n",
	"docs/reference/README.md":                "**Observed in CALYPSO:** a run, such as that of 2026-12-08 on build 7.2.20.\n",
	"docs/reference/parameters.md":            "# Parameters\n\nCALYPSO 2021 has them.\n",
	"docs/reference/functions/mod.md":         "---\nname: mod\nlabels: [Documented, Observed in CALYPSO]\n---\n",
	"docs/reference/functions/len.md":         "---\nname: len\nlabels: [Documented]\n---\n\n## Notes\n\n- **Observed in CALYPSO:** A tab counts as one.\n",
	"docs/reference/functions/abs.md":         "---\nname: abs\nlabels: [Documented]\n---\n",
	"site/content/guides/foo.md":              "# Foo\n\n**Observed in CALYPSO:** It ran ([record](https://github.com/youdoof/pcm-lang/blob/master/docs/evidence/guides/foo.md)).\n",
	"docs/evidence/README.md":                 "# Evidence files\n",
	"docs/evidence/lint.md":                   "# Evidence\n\n## What was seen\n\n- **Date:** 2026-12-08\n",
	"docs/evidence/functions/mod.md":          "# mod\n",
	"docs/evidence/functions/len.md":          "# len\n",
	"docs/evidence/guides/foo.md":             "# Foo\n",
	"site/content/reference/_index.md":        "# PCM language\n",
	"docs/grammar.md":                         "# Grammar\n\nIt may work (not verified on an installed 2021 build).\n",
	"examples/foo.md":                         "# Foo\n\n**Not verified:** It runs.\n",
	"site/content/tools/_content.gotmpl":      "",
	"docs/reference/functions/.gitattributes": "",
}

// pageFailures checks site with some files changed; an empty one goes.
func pageFailures(t *testing.T, changes map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range site {
		if _, changed := changes[name]; !changed {
			write(name, content)
		}
	}
	for name, content := range changes {
		if content != "" {
			write(name, content)
		}
	}
	failures, _, err := checkPages(root)
	if err != nil {
		t.Fatal(err)
	}
	return failures
}

func TestPagesThatPass(t *testing.T) {
	if got := pageFailures(t, nil); len(got) > 0 {
		t.Errorf("failures = %q", got)
	}
}

func TestPageRules(t *testing.T) {
	const page = "docs/reference/parameters.md"
	const link = " ([record](../evidence/lint.md))"
	const (
		date   = "a run date"
		build  = "a build number"
		noLink = "no link to an evidence file"
		clause = "the old clause"
		label  = "the old label"
	)
	for _, tt := range []struct {
		name, text string
		want       string // part of the one failure; "" for none
	}{
		{"an ISO date", "Checked on 2026-12-08.", date},
		{"a written date", "Checked on 8 December 2026.", date},
		{"an American date", "Checked on December 8, 2026.", date},
		{"a date with an abbreviated month", "Checked on Dec. 8, 2026.", date},
		{"a date in numbers", "Checked on 12/8/2026.", date},
		{"a German date", "Checked on 08.12.2026.", date},
		{"a date in a table", "| `foo` | 2026-12-08 |", date},
		{"a date in the answer of a function", "`date()` gives `12/29/2026`.", ""},
		{"a date in a script", "```pcm\nfoo = \"2026-12-08\"\n```", ""},
		{"a year", "The CALYPSO 2021 manual, p. 1-64.", ""},
		{"a build", "It ran on build 7.2.20.", build},
		{"a build number in words", "It ran on build number 20.", build},
		{"a build in code", "It ran on `7.2.20`.", build},
		{"a version", "It ran on CALYPSO 7.2.", build},
		{"a build in a comment of a script", "```pcm\nfoo = 1 // build 7.2.20\n```", build},
		{"a release of the tools", "Since `pcm-lint` v1.7.2, the installed 2021 build and 7.2 mm.", ""},
		{"the old clause", "It may work (not verified on an installed 2021 build).", clause},
		{"the old clause in capitals", "It may work (Not verified on an installed 2021 build).", clause},
		{"the old label", "**Neither label:** It may work.", label},
		{"the old label in a table", "| `foo` | Neither label |", label},
		{"the old label in code", "Its status is `Neither label`.", label},
		{"two words of a sentence", "Neither labels nor links are there.", ""},

		{"a label without a link", "**Observed in CALYPSO:** It ran.", noLink},
		{"a label without a colon", "**Observed in CALYPSO** at last.", noLink},
		{"a label that is not bold", "- Observed in CALYPSO: it ran.", noLink},
		{"a label with a link", "**Observed in CALYPSO:** It ran" + link + ".", ""},
		{"a label that is the link", "[**Observed in CALYPSO:**](../evidence/lint.md#what-was-seen) It ran.", ""},
		{"a link by reference", "**Observed in CALYPSO:** It ran.\n\n[1]: ../evidence/lint.md", ""},
		{"a group with one link", "**Observed in CALYPSO:**\n\n- One.\n- Two" + link + ".", ""},
		{"a link in the next group", "**Observed in CALYPSO:** One.\n\n**Known from use:** Two" + link + ".", noLink},
		{"a link behind a statement that is not verified", "**Observed in CALYPSO:** One.\n\n- **Not verified:** Two" + link + ".", noLink},
		{"a link in the next section", "**Observed in CALYPSO:** One.\n\n#### More\n\nTwo" + link + ".", noLink},
		{"a link to the README alone", "**Observed in CALYPSO:** It ran ([how](../evidence/README.md)).", noLink},
		{"a link shown as code", "**Observed in CALYPSO:** Write `[record](../evidence/lint.md)`.", noLink},
		{"the words in prose", "It means Observed in CALYPSO or nothing.", ""},

		{"a link to no file", "See [it](../evidence/foo.md).", "docs/evidence/foo.md does not exist"},
		{"a link to a name in other case", "See [it](../evidence/Lint.md).", "docs/evidence/Lint.md does not exist"},
		{"a link from the wrong folder", "See [it](evidence/lint.md).", "docs/reference/evidence/lint.md does not exist"},
		{"a link to no heading", "See [it](/docs/evidence/lint.md#foo).", `docs/evidence/lint.md has no heading with the anchor "foo"`},
		{"a link to the folder", "See [them](../evidence/).", ""},
		{"a link to another site", "See [it](https://example.com/evidence/foo.md).", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, ends := range []string{"\n", "\r\n"} {
				text := strings.ReplaceAll("# Parameters\n\n"+tt.text+"\n", "\n", ends)
				got := pageFailures(t, map[string]string{page: text})
				if tt.want == "" && len(got) > 0 || tt.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], page+":") || !strings.Contains(got[0], tt.want)) {
					t.Errorf("with %q: failures = %q, want one with %q", ends, got, tt.want)
				}
			}
		})
	}
}

func TestLineOfAFailure(t *testing.T) {
	got := pageFailures(t, map[string]string{"docs/reference/parameters.md": "# Parameters\n\nText.\nChecked on 2026-12-08.\n"})
	if len(got) != 1 || !strings.HasPrefix(got[0], "docs/reference/parameters.md:4: ") {
		t.Errorf("failures = %q, want one on line 4", got)
	}
}

// Every kind of page is held to every rule, and no list takes one out.
func TestEveryKindOfPage(t *testing.T) {
	faults := []struct{ text, want string }{
		{"Checked on 2026-12-08.", "looks like a run date"},
		{"It ran on build 7.2.20.", "looks like a build number"},
		{"It is Neither label.", "the old label"},
		{"It may work (not verified on an installed 2021 build).", "the old clause"},
		{"old_notes: It ran.", "the old field"},
		{"**Observed in CALYPSO:** It ran.", "has no link to an evidence file"},
	}
	for _, page := range []string{
		"docs/lint.md", "docs/fmt.md", "docs/install.md",
		"docs/reference/parameters.md", "docs/reference/attributes.md", "docs/reference/function-groups.md", "docs/reference/functions/abs.md",
		"site/content/_index.md", "site/content/about.md", "site/content/guides/foo.md", "site/content/reference/functions/_index.md",
		"editors/vscode/README.md", "editors/notepadpp/INSTALL.txt", "lexers/pygments/README.md",
	} {
		for _, fault := range faults {
			got := pageFailures(t, map[string]string{
				page: site[page] + "\n## More\n\n" + fault.text + "\n", "tools/ratchet/pages-to-do.txt": page + "\n",
			})
			if len(got) != 1 || !strings.HasPrefix(got[0], page+":") || !strings.Contains(got[0], fault.want) {
				t.Errorf("%s with %q: failures = %q, want one with %q", page, fault.text, got, fault.want)
			}
		}
	}
}

// The old label and the old clause are gone from the files that only GitHub
// shows too. The grammar keeps its text.
func TestOldFormsElsewhere(t *testing.T) {
	const old = "Text.\nNeither label (not verified on an installed 2021 build)\n"
	for _, tt := range []struct {
		file string
		want int
	}{
		{"README.md", 2},
		{"CONTRIBUTING.md", 2},
		{"docs/reference/other-names.md", 2},
		{"docs/evidence/README.md", 2},
		{"docs/agents/gates.md", 2},
		{"docs/adr/0001-foo.md", 2},
		{"examples/foo.md", 2},
		{"tools/corpus/README.md", 2},
		{"site/README.md", 2},
		{"editors/notepadpp/CHECKLIST.txt", 2},
		{"docs/grammar.md", 0},
		{"site/node_modules/foo/README.md", 0},
		{"lexers/pygments/.venv/foo/LICENSE.txt", 0},
		{"site/public/foo.txt", 0},
		{".scratch/foo.md", 0},
		{"sources/foo.md", 0},
	} {
		got := pageFailures(t, map[string]string{tt.file: old})
		if len(got) != tt.want || len(got) > 0 && !strings.HasPrefix(got[0], tt.file+":2: ") {
			t.Errorf("%s: failures = %q, want %d on line 2", tt.file, got, tt.want)
		}
	}
}

func TestEvidenceFiles(t *testing.T) {
	for _, tt := range []struct {
		name    string
		changes map[string]string
		want    string
	}{
		{"no page", map[string]string{"docs/evidence/foo.md": "# Foo\n"}, "docs/evidence/foo.md: no published page has this path"},
		{"a function without a page", map[string]string{"docs/evidence/functions/foo.md": "# foo\n"}, "docs/evidence/functions/foo.md: no published page has this path"},
		{"a page without a link", map[string]string{"docs/evidence/parameters.md": "# Parameters\n"}, "docs/evidence/parameters.md: docs/reference/parameters.md does not link to it"},
		{"a guide without a link", map[string]string{"docs/lint.md": "# Guide\n"}, "docs/evidence/lint.md: docs/lint.md does not link to it"},
		{"a function without the label", map[string]string{"docs/evidence/functions/abs.md": "# abs\n"}, "docs/evidence/functions/abs.md: docs/reference/functions/abs.md has no statement with the label Observed in CALYPSO"},
		{"a note on a function without the file", map[string]string{"docs/evidence/functions/len.md": ""}, "docs/reference/functions/len.md:8: "},
		{"a file that is no page", map[string]string{"docs/evidence/foo.txt": "x"}, "docs/evidence/foo.txt: no published page has this path"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := pageFailures(t, tt.changes)
			if tt.want == "" && len(got) > 0 || tt.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], tt.want)) {
				t.Errorf("failures = %q, want one with %q", got, tt.want)
			}
		})
	}
}

func TestPagesOfNoRepository(t *testing.T) {
	root := t.TempDir()
	if _, _, err := checkPages(root); err == nil {
		t.Error("checkPages of an empty folder returned no error")
	}
}

func TestRealPagesPass(t *testing.T) {
	failures, _, err := checkPages(filepath.Join("..", ".."))
	if err != nil || len(failures) > 0 {
		t.Errorf("err = %v, failures = %q", err, failures)
	}
}
