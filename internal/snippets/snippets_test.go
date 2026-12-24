// Package snippets checks the VS Code extension's snippets, which are written
// by hand, against the linter, the formatter and the keywords page. It holds
// tests only, and it is here because editors/vscode/ is a module of its own.
package snippets

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/format"
	"pcm-lang/internal/lint"
	"pcm-lang/internal/vocabulary"
)

const extensionDir = "../../editors/vscode"

// indent is what a tab in a snippet becomes, and pcm-fmt's default indent.
const indent = 4

// snippet is one entry of a VS Code snippet file.
type snippet struct {
	Prefix      string   `json:"prefix"`
	Body        []string `json:"body"`
	Description string   `json:"description"`
}

// stopRe matches the two forms of tab stop the snippets use: $1 and ${1:text}.
var stopRe = regexp.MustCompile(`\$(?:([0-9]+)|\{([0-9]+):([^{}$\\]*)\})`)

// expand returns the script a snippet inserts, with CR LF line ends. A tab
// stop holds the text typed gives for its number, or else its default text;
// every stop with the same number holds the same text, as in VS Code.
func (s snippet) expand(typed map[string]string) (string, error) {
	body := strings.Join(s.Body, "\r\n") + "\r\n"
	values := map[string]string{}
	for _, stop := range stopRe.FindAllStringSubmatch(body, -1) {
		if stop[2] != "" {
			values[stop[2]] = stop[3]
		}
	}
	maps.Copy(values, typed)
	script := stopRe.ReplaceAllStringFunc(body, func(text string) string {
		stop := stopRe.FindStringSubmatch(text)
		return values[stop[1]+stop[2]]
	})
	if strings.ContainsAny(script, `$\`) {
		return "", fmt.Errorf("snippet %q uses syntax this test cannot expand:\n%s", s.Prefix, script)
	}
	return strings.ReplaceAll(script, "\t", strings.Repeat(" ", indent)), nil
}

// readSnippets returns the snippets package.json registers for PCM files, by
// prefix.
func readSnippets(t *testing.T) map[string]snippet {
	t.Helper()
	var manifest struct {
		Contributes struct {
			Snippets []struct{ Language, Path string }
		}
	}
	readJSON(t, "package.json", &manifest)
	byPrefix := map[string]snippet{}
	for _, file := range manifest.Contributes.Snippets {
		if file.Language != "pcm" {
			t.Errorf("%s is registered for %q, want pcm", file.Path, file.Language)
		}
		var named map[string]snippet
		readJSON(t, file.Path, &named)
		for name, s := range named {
			if _, taken := byPrefix[s.Prefix]; taken {
				t.Errorf("%s: two snippets have the prefix %q", name, s.Prefix)
			}
			if s.Description == "" {
				t.Errorf("%s has no description", name)
			}
			byPrefix[s.Prefix] = s
		}
	}
	return byPrefix
}

func readJSON(t *testing.T, file string, into any) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(extensionDir, filepath.FromSlash(file)))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, into); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
}

// expandDefault expands a snippet as it is inserted, before the user types.
func expandDefault(t *testing.T, s snippet) string {
	t.Helper()
	script, err := s.expand(nil)
	if err != nil {
		t.Fatal(err)
	}
	return script
}

// The seven snippets, and no others: none for goto and none for measurements.
func TestSnippetsInsertTheirBlocks(t *testing.T) {
	want := map[string][]string{
		"if":         {"if condition then", "", "endif"},
		"ifelse":     {"if condition then", "", "else", "", "endif"},
		"for":        {"for i = 1 to count", "", "next i"},
		"forstep":    {"for i = 1 to count step 1", "", "next i"},
		"repeat":     {"repeat", "", "until condition"},
		"selectCase": {"selectCase value", "case 1", "", "caseElse", "", "endSelect"},
		"function":   {`defineFunctionStart("NAME")`, "", "defineFunctionEnd(result)"},
	}
	snippets := readSnippets(t)
	got, wanted := slices.Sorted(maps.Keys(snippets)), slices.Sorted(maps.Keys(want))
	if !slices.Equal(got, wanted) {
		t.Errorf("prefixes = %q, want %q", got, wanted)
	}
	for prefix, s := range snippets {
		lines := scriptLines(expandDefault(t, s))
		if !slices.Equal(lines, want[prefix]) {
			t.Errorf("%s inserts %q, want %q", prefix, lines, want[prefix])
		}
	}
}

// scriptLines returns a script's lines without the space around them.
func scriptLines(script string) []string {
	lines := strings.Split(strings.TrimSuffix(script, "\r\n"), "\r\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return lines
}

func TestLoopIndexNamesChangeTogether(t *testing.T) {
	snippets := readSnippets(t)
	for prefix, want := range map[string][]string{
		"for":     {"for row = 1 to count", "", "next row"},
		"forstep": {"for row = 1 to count step 1", "", "next row"},
	} {
		script, err := snippets[prefix].expand(map[string]string{"1": "row"})
		if err != nil {
			t.Fatal(err)
		}
		if got := scriptLines(script); !slices.Equal(got, want) {
			t.Errorf("%s with the first stop typed over = %q, want %q", prefix, got, want)
		}
	}
}

// What `pcm-lint --extra-warnings` reports. --external-params stays out: the
// placeholders name parameters no script has assigned.
func TestSnippetsHaveNoFindings(t *testing.T) {
	for prefix, s := range readSnippets(t) {
		script := expandDefault(t, s)
		findings, _ := lint.Analyze(script, lint.Options{ExtraWarnings: true})
		for _, f := range append(lint.BareLineFeedFindings(script), findings...) {
			t.Errorf("%s:%d: %s: %s [%s]", prefix, f.Line, f.Kind, f.Message, f.Check)
		}
	}
}

// pcm-fmt may only empty the blank body lines, which hold the indent the
// cursor lands on.
func TestSnippetsAreFormatted(t *testing.T) {
	blank := regexp.MustCompile(`(?m)^ +(\r?)$`)
	for prefix, s := range readSnippets(t) {
		script := expandDefault(t, s)
		formatted, notes, err := format.Format(script, indent)
		if err != nil || len(notes) > 0 {
			t.Errorf("%s: notes %v, error %v", prefix, notes, err)
		}
		if want := blank.ReplaceAllString(script, "$1"); formatted != want {
			t.Errorf("%s: pcm-fmt gives\n%q, want\n%q", prefix, formatted, want)
		}
	}
}

// blocksWithoutSnippet returns the blocks of the keywords page that no
// snippet inserts from the opening word to the closing one.
func blocksWithoutSnippet(words []vocabulary.Word, snippets map[string]snippet) ([]string, error) {
	closers := map[string]string{}
	for _, word := range words {
		if word.Role == vocabulary.Closes {
			closers[word.Block] = word.Text
		}
	}
	covered := map[string]bool{}
	for _, s := range snippets {
		script, err := s.expand(nil)
		if err != nil {
			return nil, err
		}
		lines := scriptLines(script)
		opener, _, _ := strings.Cut(lines[0], " ")
		closer, _, _ := strings.Cut(lines[len(lines)-1], " ")
		covered[opener] = covered[opener] || closers[opener] == closer
	}
	var missing []string
	for _, word := range words {
		if word.Role == vocabulary.Opens && !covered[word.Text] {
			missing = append(missing, word.Text)
		}
	}
	return missing, nil
}

func TestEveryBlockHasASnippet(t *testing.T) {
	keywords, err := vocabulary.ReadKeywords("../../docs/reference/keywords.md")
	if err != nil {
		t.Fatal(err)
	}
	snippets := readSnippets(t)
	missing, err := blocksWithoutSnippet(keywords.Words, snippets)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Errorf("no snippet for the blocks %q of docs/reference/keywords.md", missing)
	}

	// The check itself: a block added to the page is reported.
	added := append(slices.Clone(keywords.Words),
		vocabulary.Word{Text: "while", Block: "while", Role: vocabulary.Opens},
		vocabulary.Word{Text: "endWhile", Block: "while", Role: vocabulary.Closes})
	missing, err = blocksWithoutSnippet(added, snippets)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(missing, []string{"while"}) {
		t.Errorf("with a while block added, the blocks without a snippet = %q, want while", missing)
	}
}
