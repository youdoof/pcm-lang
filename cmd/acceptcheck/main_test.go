package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"pcm-lang/internal/lint"
)

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }

func TestParseManifest(t *testing.T) {
	data := "\ufeff" + `{"comment": "c", "cases": [
		{"name": "one", "args": ["a.txt"], "expect": {"exit": 1, "stdout": "x\n", "stderr": ""}},
		{"name": "two", "args": [], "stage": "missing",
		 "expect": {"exit": 0, "stdout": "", "stderr": ""},
		 "expect_windows": {"stderr": "win\n"}}
	]}`
	m, err := parseManifest([]byte(data))
	if err != nil {
		t.Fatalf("parseManifest: %v", err)
	}
	if len(m.Cases) != 2 {
		t.Fatalf("cases = %d, want 2", len(m.Cases))
	}
	two := m.Cases[1]
	if two.Stage != "missing" || two.ExpectWindows == nil || *two.ExpectWindows.Stderr != "win\n" {
		t.Errorf("case two parsed as %+v", two)
	}
	if two.ExpectWindows.Exit != nil || two.ExpectWindows.Stdout != nil {
		t.Errorf("unset override fields should stay nil: %+v", two.ExpectWindows)
	}
}

func TestParseManifestRejectsUnknownFields(t *testing.T) {
	_, err := parseManifest([]byte(`{"cases": [{"name": "x", "args": [], "expect": {}, "expect_macos": {}}]}`))
	if err == nil {
		t.Fatal("an unknown case field must be an error, not silently ignored")
	}
}

func TestSubstitute(t *testing.T) {
	subs := placeholders("/tmp/run", "/", "v1.2.3")
	got := substitute("{run_dir}{p}a.txt says {version}", subs)
	if want := "/tmp/run/a.txt says v1.2.3"; got != want {
		t.Errorf("substitute = %q, want %q", got, want)
	}
	// {guide_ref} is the Git ref the help text's guide URL points at: the
	// release tag, or master for an unstamped dev build.
	for version, want := range map[string]string{"v1.2.3": "blob/v1.2.3/", "dev": "blob/master/"} {
		got := substitute("blob/{guide_ref}/", placeholders("/tmp/run", "/", version))
		if got != want {
			t.Errorf("version %s: {guide_ref} = %q, want %q", version, got, want)
		}
	}
}

func TestExpectedForAppliesOnlyTheHostOverride(t *testing.T) {
	c := acceptCase{
		Expect:        outcome{Exit: 1, Stdout: "{run_dir}{p}a\n", Stderr: "linux\n"},
		ExpectWindows: &override{Stderr: strPtr("win {version}\n"), Exit: intPtr(2)},
		ExpectLinux:   &override{Stdout: strPtr("only linux\n")},
	}
	subs := placeholders(`C:\run`, `\`, "dev")

	win := expectedFor(c, "windows", subs)
	if want := (outcome{Exit: 2, Stdout: "C:\\run\\a\n", Stderr: "win dev\n"}); win != want {
		t.Errorf("windows = %+v, want %+v", win, want)
	}
	lin := expectedFor(c, "linux", placeholders("/run", "/", "dev"))
	if want := (outcome{Exit: 1, Stdout: "only linux\n", Stderr: "linux\n"}); lin != want {
		t.Errorf("linux = %+v, want %+v", lin, want)
	}
}

func TestCompare(t *testing.T) {
	want := outcome{Exit: 1, Stdout: "a\n", Stderr: ""}
	if problems := compare(want, want); len(problems) != 0 {
		t.Errorf("equal outcomes reported %v", problems)
	}
	problems := compare(want, outcome{Exit: 0, Stdout: "a\r\n", Stderr: ""})
	if len(problems) != 3 {
		t.Fatalf("problems = %v, want exit plus stdout expected/actual", problems)
	}
	joined := strings.Join(problems, "\n")
	for _, part := range []string{"exit: expected 1, actual 0", `stdout: expected "a\n"`, `stdout: actual   "a\r\n"`} {
		if !strings.Contains(joined, part) {
			t.Errorf("problems %q lack %q", joined, part)
		}
	}
}

// writeTree creates files (path -> content) under root.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// listTree returns every file under root as slash paths with contents.
func listTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		data, err := os.ReadFile(path)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestStage(t *testing.T) {
	fixtures := t.TempDir()
	writeTree(t, fixtures, map[string]string{
		"a.txt":         "root a",
		"folder/b.txt":  "nested b",
		"missing/a.txt": "missing a",
		"missing/m.txt": "missing m",
		"added/d.txt":   "added d",
	})

	plain := t.TempDir()
	if err := stage(fixtures, "", plain); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"a.txt": "root a", "folder/b.txt": "nested b"}
	if got := listTree(t, plain); !reflect.DeepEqual(got, want) {
		t.Errorf("unstaged run dir = %v, want %v", got, want)
	}

	staged := t.TempDir()
	if err := stage(fixtures, "missing", staged); err != nil {
		t.Fatal(err)
	}
	want = map[string]string{"a.txt": "missing a", "m.txt": "missing m", "folder/b.txt": "nested b"}
	if got := listTree(t, staged); !reflect.DeepEqual(got, want) {
		t.Errorf("staged run dir = %v, want %v", got, want)
	}
}

func TestStageRejectsUnknownFolder(t *testing.T) {
	if err := stage(t.TempDir(), "nope", t.TempDir()); err == nil {
		t.Fatal("staging a missing folder must fail")
	}
}

func TestRunCase(t *testing.T) {
	fixtures := t.TempDir()
	writeTree(t, fixtures, map[string]string{"a.txt": "x"})
	c := acceptCase{
		Name:   "reports run dir",
		Args:   []string{"{run_dir}{p}a.txt", "--version={version}"},
		Expect: outcome{Exit: 1, Stdout: "{run_dir}{p}a.txt\n"},
	}

	var gotArgs []string
	var sawFixture bool
	fake := func(dir string, args []string, _ string) (outcome, error) {
		gotArgs = args
		_, err := os.Stat(filepath.Join(dir, "a.txt"))
		sawFixture = err == nil
		return outcome{Exit: 1, Stdout: args[0] + "\n"}, nil
	}

	_, problems, err := runCase(fixtures, c, "v9", fake)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("problems = %v", problems)
	}
	if !sawFixture {
		t.Error("fixtures were not staged into the run directory")
	}
	if len(gotArgs) != 2 || !strings.HasSuffix(gotArgs[0], string(filepath.Separator)+"a.txt") || gotArgs[1] != "--version=v9" {
		t.Errorf("args = %q", gotArgs)
	}
	if strings.Contains(gotArgs[0], "{") {
		t.Errorf("placeholder left in args: %q", gotArgs[0])
	}
}

// A case may feed standard input, and says which files the run leaves
// changed. Any other change to the run directory is a mismatch.
func TestRunCaseChecksStdinAndFiles(t *testing.T) {
	fixtures := t.TempDir()
	writeTree(t, fixtures, map[string]string{"a.txt": "old", "folder/b.txt": "same"})
	write := func(files map[string]string) runner {
		return func(dir string, _ []string, stdin string) (outcome, error) {
			writeTree(t, dir, files)
			return outcome{Stdout: stdin}, nil
		}
	}
	for name, tc := range map[string]struct {
		writes, expect map[string]string
		problems       []string
	}{
		"nothing written":          {nil, nil, nil},
		"the expected change":      {map[string]string{"a.txt": "new"}, map[string]string{"a.txt": "new"}, nil},
		"a change nobody expected": {map[string]string{"folder/b.txt": "new"}, nil, []string{`folder/b.txt: expected "same"`, `folder/b.txt: actual   "new"`}},
		"a missing change":         {nil, map[string]string{"a.txt": "new"}, []string{`a.txt: expected "new"`, `a.txt: actual   "old"`}},
		"a file left behind":       {map[string]string{"c.txt": "x"}, nil, []string{"c.txt: the run left this file behind"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := acceptCase{Stdin: "in", Expect: outcome{Stdout: "in"}, ExpectFiles: tc.expect}
			_, problems, err := runCase(fixtures, c, "dev", write(tc.writes))
			if err != nil || !reflect.DeepEqual(problems, tc.problems) {
				t.Errorf("problems = %q, %v; want %q", problems, err, tc.problems)
			}
		})
	}
}

func TestRunReportsFailuresAndCounts(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"fixtures/a.txt": "x",
		"manifest.json": `{"cases": [
			{"name": "good", "args": ["ok"], "expect": {"exit": 0, "stdout": "", "stderr": ""}},
			{"name": "bad", "args": ["no"], "expect": {"exit": 0, "stdout": "", "stderr": ""}}
		]}`,
	})
	fake := func(dir string, args []string, _ string) (outcome, error) {
		if args[0] == "ok" {
			return outcome{}, nil
		}
		return outcome{Exit: 1}, nil
	}
	var stdout, stderr strings.Builder
	code := runSuite(filepath.Join(root, "manifest.json"), "dev", fake, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "PASS good") || !strings.Contains(stderr.String(), "FAIL bad") {
		t.Errorf("stdout %q / stderr %q", stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "FINAL ACCEPTANCE: FAIL") {
		t.Errorf("missing final FAIL line in %q", stderr.String())
	}
}

func TestRunRequiresExe(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
}

func TestManifestCasesAllParse(t *testing.T) {
	for _, suite := range []string{"acceptance", "acceptance-fmt"} {
		t.Run(suite, func(t *testing.T) { checkManifestParses(t, suite) })
	}
}

func checkManifestParses(t *testing.T, suite string) {
	data, err := os.ReadFile(filepath.Join("..", "..", "tools", suite, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := parseManifest(data)
	if err != nil {
		t.Fatalf("committed manifest: %v", err)
	}
	stages := map[string]bool{}
	for _, c := range m.Cases {
		if c.Stage != "" {
			stages[c.Stage] = true
		}
	}
	var names []string
	for s := range stages {
		names = append(names, s)
	}
	sort.Strings(names)
	for _, s := range names {
		if _, ok := skipped[s]; !ok {
			t.Errorf("stage folder %q is not excluded from the root copy", s)
		}
	}
}

// TestManifestCoversEveryCheck fails when a check has no acceptance case: its
// printed line and exit status are part of the CLI contract (ADR 0003), so a
// new check needs a case as well as a corpus fragment.
func TestManifestCoversEveryCheck(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "tools", "acceptance", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := parseManifest(data)
	if err != nil {
		t.Fatalf("committed manifest: %v", err)
	}
	var printed strings.Builder
	for _, c := range m.Cases {
		printed.WriteString(c.Expect.Stdout)
	}
	for _, check := range lint.Checks {
		if !strings.Contains(printed.String(), " ["+string(check)+"]\n") {
			t.Errorf("no acceptance case prints a %s finding", check)
		}
	}
}
