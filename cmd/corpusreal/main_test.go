package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadManifestValidation(t *testing.T) {
	write := func(t *testing.T, body string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "manifest.json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "valid",
			body: `{"files":[{"path":"a.para","note":"clean","expect":[]},{"path":"b.para","flags":["-x"],"expect":[{"line":2,"kind":"warning","message":"m"}]}]}`,
		},
		{
			name: "empty path",
			body: `{"files":[{"path":"","expect":[]}]}`,
			want: "empty path",
		},
		{
			name: "absolute path",
			body: `{"files":[{"path":"/tmp/a.para","expect":[]}]}`,
			want: "must be relative",
		},
		{
			name: "parent path",
			body: `{"files":[{"path":"../a.para","expect":[]}]}`,
			want: "must be relative",
		},
		{
			name: "duplicate",
			body: `{"files":[{"path":"a.para","expect":[]},{"path":"a.para","expect":[]}]}`,
			want: "more than once",
		},
		{
			name: "unknown flag",
			body: `{"files":[{"path":"a.para","flags":["-v"],"expect":[]}]}`,
			want: "unknown flag",
		},
		{
			name: "bad line",
			body: `{"files":[{"path":"a.para","expect":[{"line":0,"kind":"error","message":"m"}]}]}`,
			want: "line must be positive",
		},
		{
			name: "bad kind",
			body: `{"files":[{"path":"a.para","expect":[{"line":1,"kind":"note","message":"m"}]}]}`,
			want: "is not error, warning, or advisory",
		},
		{
			name: "empty message",
			body: `{"files":[{"path":"a.para","expect":[{"line":1,"kind":"error","message":""}]}]}`,
			want: "empty message",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, problems := readManifest(write(t, test.body))
			if test.want == "" {
				if len(problems) > 0 {
					t.Fatalf("unexpected problems: %q", problems)
				}
				return
			}
			if !contains(problems, test.want) {
				t.Fatalf("problems %q do not contain %q", problems, test.want)
			}
		})
	}
}

func TestUnmanifestedScripts(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.para", "B.PARA", "notes.txt", "sub/c.para"} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("total = 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	listed := map[string]fileExpectation{"a.para": {}}
	got, err := unmanifestedScripts(dir, listed)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "B.PARA,sub/c.para" {
		t.Fatalf("unmanifested = %q, want B.PARA,sub/c.para", got)
	}
}

func TestCheckFileMatches(t *testing.T) {
	file := fileExpectation{
		Path:   "a.para",
		Expect: []expectation{{Line: 2, Kind: "error", Message: "m"}},
	}
	run := func(exe, dir string, args []string) diagnostic {
		return diagnostic{stdout: "a.para:2: error: m\n", code: 1}
	}
	if problems := checkFile("pcm-lint", ".", file, run); len(problems) > 0 {
		t.Fatalf("unexpected problems: %q", problems)
	}
}

func TestCheckFileReportsUnexpectedExit(t *testing.T) {
	file := fileExpectation{Path: "a.para"}
	run := func(exe, dir string, args []string) diagnostic {
		return diagnostic{stdout: "a.para:2: warning: m\n", code: 0}
	}
	problems := checkFile("pcm-lint", ".", file, run)
	if !contains(problems, "unexpected finding: line 2: warning: m") {
		t.Fatalf("problems = %q, want the unexpected finding", problems)
	}
}

// The two failure modes the report exists to surface must fire on their own.
func TestDiffUnexpectedFinding(t *testing.T) {
	problems := diff(nil, []finding{{Line: 2, Kind: "warning", Message: "surprise"}})
	if len(problems) != 1 || !strings.Contains(problems[0], "unexpected finding: line 2: warning: surprise") {
		t.Fatalf("problems = %q, want one unexpected finding", problems)
	}
}

func TestDiffMissingExpectedFinding(t *testing.T) {
	problems := diff([]expectation{{Line: 4, Kind: "error", Message: "expected"}}, nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "missing expected finding: line 4: error: expected") {
		t.Fatalf("problems = %q, want one missing expected finding", problems)
	}
}

func TestParseFindingsRejectsNotesAndForeignPaths(t *testing.T) {
	_, problems := parseFindings("a.para", "a.para:1: note: coverage\nother.para:1: error: m\n")
	if !contains(problems, "names kind") || !contains(problems, "unrecognized output line") {
		t.Fatalf("problems = %q, want a kind problem and a foreign-path problem", problems)
	}
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if strings.Contains(item, want) {
			return true
		}
	}
	return false
}
