package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// buildTools builds pcm-lint and pcm-fmt and returns runners for them, so the
// tests below see what the real tools print.
func buildTools(t *testing.T) publishedTools {
	t.Helper()
	dir := t.TempDir()
	build := func(name string) string {
		exe := filepath.Join(dir, name)
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		if out, err := exec.Command("go", "build", "-o", exe, "../"+name).CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", name, err, out)
		}
		return exe
	}
	return publishedTools{lint: runLint(build("pcm-lint")), format: runFormat(build("pcm-fmt"))}
}

// publish writes the files into a directory of their own and returns it.
func publish(t *testing.T, files map[string]string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "docs")
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func fence(body string) string { return "```pcm\n" + body + "```\n" }

const (
	clean       = "total = 1\r\n"
	unclosed    = "total = 1\r\nif total == 1 then\r\n    total = 2\r\n"
	unclosedMD  = "total = 1\nif total == 1 then\n    total = 2\n"
	caseTwins   = "result = 1\nRESULT = 2\n"
	expectBlock = "<!-- docscheck-expect: 2: error [unclosed-block] -->\n"
	expectFile  = "<!-- docscheck-expect bad.para: 2: error [unclosed-block] -->\n"
	showsOutput = "<!-- docscheck-output: my job.txt -->\n"
	outputBlock = "```text\nmy job.txt:2: error: Missing endif for this if block. [unclosed-block]\n```\n"
)

func TestPublishedExamples(t *testing.T) {
	tools := buildTools(t)
	for _, test := range []struct {
		name  string
		files map[string]string
		want  []string // each failure's start, after the directory
	}{
		{"a formatted, clean script file and block",
			map[string]string{"a.para": clean, "sub/a.md": "# A\n\n" + fence("total = 1\n")}, nil},
		{"a page with CR LF line ends",
			map[string]string{"a.md": strings.ReplaceAll("# A\n\n"+expectBlock+"\n"+fence(unclosedMD), "\n", "\r\n")}, nil},
		{"a command block, marked", map[string]string{"a.para": clean, "a.md": "<!-- docscheck-not-a-script: a command -->\n```sh\npcm-fmt a.para\n```\n"}, nil},

		{"an unformatted script file", map[string]string{"a.para": clean + "total=2\r\n"},
			[]string{`a.para:2: not formatted: pcm-fmt writes "total = 2\r\n" for "total=2\r\n"`}},
		{"an unformatted block", map[string]string{"a.md": "# A\n\n" + fence("total = 1\ntotal=2\n")},
			[]string{`a.md:5: not formatted: `}},
		{"blank lines too many", map[string]string{"a.para": clean + "   \r\n"},
			[]string{`a.para:2: not formatted: pcm-fmt writes "\r\n" for "   \r\n"`}},

		{"a line pcm-fmt leaves alone in a script file", map[string]string{"a.para": clean + "if\ttotal==1   then\r\nendif\r\n"},
			[]string{"a.para:2: unexpected note: CALYPSO may not read this line as the if ", "a.para:2: unexpected note: The tab after this if "}},
		{"a line pcm-fmt leaves alone in a block", map[string]string{"a.md": fence("for\ti=1   to 3\nnext i\n")},
			[]string{"a.md:2: unexpected note: CALYPSO may not read this line as the for ", "a.md:2: unexpected note: The tab after this for "}},
		{"a note on a line with no marker", map[string]string{"a.md": expectBlock + fence("total = 1\nif total == 1 then\n    gotoCount=1\n")},
			[]string{"a.md:5: unexpected note: CALYPSO may read this line as a goto line", "a.md:5: unexpected finding: warning: "}},
		{"a second note on a marked line", map[string]string{"a.md": expectBlock + fence("total = 1\nif\ttotal==1   then\n")},
			[]string{"a.md:4: unexpected note: The tab after this if "}},

		{"a finding in a script file", map[string]string{"bad.para": unclosed},
			[]string{"bad.para:2: unexpected note: This if block has no endif line", "bad.para:2: unexpected finding: error: Missing endif for this if block. [unclosed-block]"}},
		{"a finding in a block", map[string]string{"a.md": "# A\n\n" + fence(unclosedMD)},
			[]string{"a.md:5: unexpected note: This if block has no endif line", "a.md:5: unexpected finding: error: "}},
		{"a finding of --extra-warnings", map[string]string{"a.md": fence(caseTwins)},
			[]string{"a.md:3: unexpected finding: warning: "}},
		{"a finding of --external-params", map[string]string{"a.md": fence("total = slots + 1\n")},
			[]string{"a.md:2: unexpected finding: advisory: "}},

		{"the finding the marker names", map[string]string{"a.md": expectBlock + "\n" + fence(unclosedMD),
			"b.md": expectFile, "bad.para": unclosed}, nil},
		{"a marked file that is clean", map[string]string{"b.md": expectFile, "bad.para": clean},
			[]string{"b.md:1: missing finding: bad.para does not draw 2: error [unclosed-block]"}},
		{"a marked block that is clean", map[string]string{"a.md": expectBlock + "\n" + fence("total = 1\n")},
			[]string{"a.md:1: missing finding: the script at line 3 does not draw 2: error [unclosed-block]"}},
		{"another line than the marker's", map[string]string{"a.md": strings.Replace(expectBlock, "2:", "3:", 1) + fence(unclosedMD)},
			[]string{"a.md:4: unexpected note: This if block has no endif line", "a.md:1: missing finding: ", "a.md:4: unexpected finding: "}},
		{"another kind than the marker's", map[string]string{"a.md": strings.Replace(expectBlock, "error", "warning", 1) + fence(unclosedMD)},
			[]string{"a.md:1: missing finding: ", "a.md:4: unexpected finding: "}},
		{"another check than the marker's", map[string]string{"a.md": strings.Replace(expectBlock, "unclosed-block", "case-twin-name", 1) + fence(unclosedMD)},
			[]string{"a.md:1: missing finding: ", "a.md:4: unexpected finding: "}},
		{"a finding the marker does not name", map[string]string{"a.md": expectBlock + fence(unclosedMD+"    TOTAL = 2\n")},
			[]string{"a.md:6: unexpected finding: warning: "}},
		{"the same finding marked twice", map[string]string{"a.md": expectBlock + expectBlock + fence(unclosedMD)},
			[]string{"a.md:2: missing finding: "}},
		{"a marked script that is not formatted", map[string]string{"a.md": "<!-- docscheck-expect: 1: error [unclosed-block] -->\n" + fence("if ready==1 then\n")},
			[]string{"a.md:3: not formatted: "}},

		{"a marked template", map[string]string{"a.para": clean, "a.md": "<!-- docscheck-not-a-script: a syntax template -->\n\n" + fence("if CONDITION then\n    ...\n")}, nil},
		{"a template with no marker", map[string]string{"a.md": fence("if CONDITION then\n    ...\n")},
			[]string{"a.md:2: unexpected note: This if block has no endif line.", "a.md:3: unexpected note: This line cannot be read in full",
				"a.md:2: unexpected finding: error: ", "a.md:3: unexpected finding: error: "}},
		{"a template marker with no reason", map[string]string{"a.md": "<!-- docscheck-not-a-script: -->\n" + fence("...\n")},
			[]string{"a.md:1: malformed marker", "a.md:3: unexpected note: This line cannot be read in full", "a.md:3: unexpected finding: "}},
		{"both markers on one block", map[string]string{"a.md": "<!-- docscheck-not-a-script: a template -->\n" + expectBlock + fence(unclosedMD)},
			[]string{"a.md:2: a block marked docscheck-not-a-script cannot expect a finding"}},

		{"a marker with no block under it", map[string]string{"a.md": expectBlock + "\nProse.\n\n" + fence(unclosedMD)},
			[]string{"a.md:1: a marker with no code block right after it", "a.md:7: unexpected note: This if block has no endif line", "a.md:7: unexpected finding: "}},
		{"a marker above a command", map[string]string{"a.para": clean, "a.md": expectBlock + "```sh\nls\n```\n"},
			[]string{"a.md:2: cannot tell whether this code block"}},
		{"a marker for a file that is not there", map[string]string{"a.para": clean, "b.md": expectFile},
			[]string{"b.md:1: a marker for bad.para, which is not a script in this directory"}},
		{"a misspelled marker", map[string]string{"a.md": "<!-- docscheck-expects: 2: error [unclosed-block] -->\n" + fence("total = 1\n")},
			[]string{"a.md:1: malformed marker"}},
		{"an indented marker", map[string]string{"a.md": "  " + expectBlock + fence("total = 1\n")},
			[]string{"a.md:1: malformed marker"}},
		{"a marker of the guides", map[string]string{"a.md": "<!-- docscheck-flags: -x -->\n" + fence("total = 1\n")},
			[]string{"a.md:1: malformed marker"}},

		{"a script tagged text", map[string]string{"a.md": "```text\ntotal = 1\n```\n"}, []string{"a.md:1: cannot tell whether this code block"}},
		{"a script tagged as a command", map[string]string{"a.md": "```sh\ntotal=1\n```\n"}, []string{"a.md:1: cannot tell whether this code block"}},
		{"no fence tag", map[string]string{"a.md": "```\ntotal = 1\n```\n"}, []string{"a.md:1: cannot tell whether this code block"}},
		{"another fence tag, marked", map[string]string{"a.para": clean, "a.md": "<!-- docscheck-not-a-script: output -->\n```json\n{}\n```\n"}, nil},
		{"output, marked", map[string]string{"a.para": clean, "a.md": "<!-- docscheck-not-a-script: output -->\n```text\njob:1: error: x.\n```\n"}, nil},
		{"a fence in a list", map[string]string{"a.md": "- item:\n\n  ```pcm\n  total=1\n  ```\n"}, []string{"a.md:3: a code block docscheck cannot read"}},
		{"a fence on a list item's line", map[string]string{"a.md": "1. ```pcm\n   total=1\n   ```\n"}, []string{"a.md:1: a code block docscheck cannot read"}},
		{"a fence in a quotation", map[string]string{"a.md": "> ```pcm\n> total=1\n> ```\n"}, []string{"a.md:1: a code block docscheck cannot read"}},
		{"a tilde fence", map[string]string{"a.md": "~~~pcm\ntotal=1\n~~~\n"}, []string{"a.md:1: a code block docscheck cannot read"}},
		{"an indented code block", map[string]string{"a.md": "Prose:\n\n    total=1\n"}, []string{"a.md:3: a code block docscheck cannot read"}},
		{"an indented code block after a heading", map[string]string{"a.md": "# A\n    total=1\n"}, []string{"a.md:2: a code block docscheck cannot read"}},
		{"an indented code block after a fence", map[string]string{"a.md": fence("total = 1\n") + "\ttotal=1\n"}, []string{"a.md:4: a code block docscheck cannot read"}},
		{"an indented line in a paragraph", map[string]string{"a.para": clean, "a.md": "- Some prose\n    that goes on.\n"}, nil},
		{"an HTML code block in capitals", map[string]string{"a.md": "<PRE>total=1</PRE>\n"}, []string{"a.md:1: a code block docscheck cannot read"}},
		{"an HTML code block", map[string]string{"a.md": "<pre>total=1</pre>\n"}, []string{"a.md:1: a code block docscheck cannot read"}},
		{"a fence never closed", map[string]string{"a.md": "# A\n\n```pcm\ntotal = 1\n"}, []string{"a.md:3: a code block docscheck cannot read"}},
		{"a longer closing fence", map[string]string{"a.md": fence("total = 1\n") + "\n```pcm\ntotal = 1\n````\n"}, []string{"a.md:5: a code block docscheck cannot read"}},

		{"the output shown for the script above", map[string]string{"a.md": expectBlock + fence(unclosedMD) + "\nIt prints:\n\n" + showsOutput + outputBlock}, nil},
		{"output that pcm-lint does not print", map[string]string{"a.md": expectBlock + fence(unclosedMD) + "\n" + showsOutput + "```text\nmy job.txt:3: error: Missing endif.\n```\n"}, []string{"a.md:9: pcm-lint prints other output for the script at line 2"}},
		{"output with no script above", map[string]string{"a.md": showsOutput + outputBlock + fence("total = 1\n")}, []string{"a.md:2: output with no script above it"}},
		{"output tagged as a script", map[string]string{"a.md": expectBlock + fence(unclosedMD) + "\n" + showsOutput + fence("total = 1\n")}, []string{"a.md:9: tag output ```text"}},
		{"output that expects a finding", map[string]string{"a.md": fence("total = 1\n") + "\n" + expectBlock + showsOutput + outputBlock}, []string{"a.md:6: a block of output cannot carry another marker"}},
		{"output marker with no file name", map[string]string{"a.md": fence("total = 1\n") + "\n<!-- docscheck-output -->\n" + outputBlock}, []string{"a.md:5: malformed marker", "a.md:6: cannot tell whether this code block is a script"}},

		{"a Hugo file that makes pages from data", map[string]string{"a.md": fence("total = 1\n"), "_content.gotmpl": "{{ $x }}\n"}, nil},
		{"a file of another type", map[string]string{"a.para": clean, "b.pcm": clean}, []string{"b.pcm: neither a .para script nor a .md page"}},
		{"no script at all", map[string]string{"a.md": "# A\n"}, []string{": no script to check"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := publish(t, test.files)
			failures, _ := checkPublished([]string{root}, tools)
			for i, failure := range failures {
				failure = strings.TrimPrefix(strings.TrimPrefix(failure, root), string(filepath.Separator))
				if i < len(test.want) && strings.HasPrefix(failure, test.want[i]) {
					failure = test.want[i]
				}
				failures[i] = failure
			}
			if len(failures)+len(test.want) > 0 && !reflect.DeepEqual(failures, test.want) {
				t.Errorf("failures:\n%s\nwant:\n%s", strings.Join(failures, "\n"), strings.Join(test.want, "\n"))
			}
		})
	}
}

// A directory with no script, or one that is gone, fails: moving the examples
// cannot turn the check off.
func TestEveryPublishedDirectoryNeedsAScript(t *testing.T) {
	tools := buildTools(t)
	full, empty := publish(t, map[string]string{"a.para": clean, "b.md": fence("total = 1\n")}), t.TempDir()
	failures, matched := checkPublished([]string{full}, tools)
	if want := full + ": 2 scripts are formatted and draw only the findings they are marked with\n"; len(failures) != 0 || matched != want {
		t.Errorf("checkPublished() = %q, %q, want %q", failures, matched, want)
	}
	for _, root := range []string{empty, filepath.Join(empty, "gone")} {
		if failures, _ := checkPublished([]string{full, root}, tools); len(failures) != 1 || !strings.HasPrefix(failures[0], root) {
			t.Errorf("checkPublished(%s) = %q, want one failure naming the directory", root, failures)
		}
	}
}
