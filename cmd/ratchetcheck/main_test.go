package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/todo"
)

// TestMain drops Git's own variables. In a pre-commit hook they name the index of
// the real repository, and the throwaway ones here would write to it.
func TestMain(m *testing.M) {
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "GIT_") {
			os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

// repo returns a throwaway repository whose origin/master holds files.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write(t, dir, files)
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "-m", "base")
	git(t, dir, "update-ref", "refs/remotes/origin/master", "HEAD")
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func base() map[string]string {
	return map[string]string{
		floorsFile:                  "# floors\ninternal/lint 99.7\ninternal/format 100\n",
		allowedFile:                 "# allowed\n",
		"Makefile":                  ".PHONY: verify\nverify: vet test cover\n",
		tsconfigFiles[0]:            `{"compilerOptions": {"strict": true, "skipLibCheck": false, "target": "ES2023"}, "include": ["src", "test"]}`,
		".github/workflows/ci.yml":  "jobs:\n  a:\n    steps:\n      # make old\n      - run: make verify\n      - run: go test -count=1 ./...\n",
		"staticcheck.conf":          "checks = [\"all\", \"-ST1000\"]\n",
		"site/tsconfig.json":        `{"compilerOptions": {"strict": true, "checkJs": true}}`,
		"lexers/pygments/mypy.ini":  "[mypy]\nstrict = true\n",
		".shellcheckrc":             "external-sources=true\n",
		"lexers/pygments/ruff.toml": "[lint]\nselect = [\"E\", \"F\"]\nignore = [\"RUF012\"]\n",
		"biome.json":                `{"formatter": {}, "linter": {"rules": {"preset": "recommended", "style": {"useConst": "off"}}}}`,
		"a_test.go":                 "package a\n\nfunc f() { t.Skip(\"why\") }\n",
	}
}

func TestLoosening(t *testing.T) {
	cases := []struct {
		name   string
		change map[string]string
		want   []string // the key of each fault
	}{
		{"nothing changed", nil, nil},
		{"tighter is fine", map[string]string{
			floorsFile:       "internal/lint 99.8\ninternal/format 100\ninternal/new 50\n",
			"Makefile":       "verify: vet test cover extra\n",
			"a_test.go":      "package a\n",
			tsconfigFiles[0]: `{"compilerOptions": {"strict": true, "noUnusedLocals": true}, "include": ["src", "test", "more"]}`,
		}, nil},
		{"a floor lowered", map[string]string{floorsFile: "internal/lint 99.6\ninternal/format 100\n"}, []string{"coverage internal/lint"}},
		{"a floor removed", map[string]string{floorsFile: "internal/lint 99.7\n"}, []string{"coverage internal/format"}},
		{"a gate dropped from verify", map[string]string{"Makefile": "verify: vet test\n"}, []string{"verify cover"}},
		{"a strict option off", map[string]string{tsconfigFiles[0]: `{"compilerOptions": {"strict": false}, "include": ["src", "test"]}`}, []string{"tsconfig editors/vscode strict"}},
		{"a strict option gone", map[string]string{tsconfigFiles[0]: `{"compilerOptions": {}, "include": ["src", "test"]}`}, []string{"tsconfig editors/vscode strict"}},
		{"library checks skipped", map[string]string{tsconfigFiles[0]: `{"compilerOptions": {"strict": true, "skipLibCheck": true}, "include": ["src", "test"]}`}, []string{"tsconfig editors/vscode skipLibCheck"}},
		{"a folder no longer type-checked", map[string]string{tsconfigFiles[0]: `{"compilerOptions": {"strict": true}, "include": ["src"]}`}, []string{"tsconfig editors/vscode include test"}},
		{"a strict option of the site off", map[string]string{"site/tsconfig.json": `{"compilerOptions": {"checkJs": true}}`}, []string{"tsconfig site strict"}},
		{"mypy no longer strict", map[string]string{"lexers/pygments/mypy.ini": "[mypy]\nstrict = false\n"}, []string{"lint mypy.ini strict"}},
		{"mypy with an exception", map[string]string{"lexers/pygments/mypy.ini": "[mypy]\nstrict = true\nignore_errors = true\n"}, []string{"lint mypy.ini ignore_errors"}},
		{"a CI command gone, the comment left", map[string]string{".github/workflows/ci.yml": "# make verify\n      - run: go test -count=1 ./...\n"}, []string{"ci ci.yml make verify"}},
		{"a CI failure ignored", map[string]string{".github/workflows/ci.yml": base()[".github/workflows/ci.yml"] + "        continue-on-error: true\n"}, []string{"suppression continue-on-error"}},
		{"a new skip in an untracked file", map[string]string{"b_test.go": "package a\n\nfunc g() { t.SkipNow() }\n"}, []string{"suppression skip"}},
		{"a TypeScript suppression", map[string]string{"x.ts": "// @ts-ignore\nconst a = b as any;\n"}, []string{"suppression @ts-ignore", "suppression as any"}},
		{"a Go check off", map[string]string{"staticcheck.conf": "checks = [\"all\", \"-ST1000\", \"-SA4006\"]\n"}, []string{"lint staticcheck.conf -SA4006"}},
		{"Go checks no longer all", map[string]string{"staticcheck.conf": "checks = [\"inherit\"]\n"}, []string{"lint staticcheck.conf all"}},
		{"a shell check off", map[string]string{".shellcheckrc": "disable=SC2086\n"}, []string{"lint .shellcheckrc SC2086"}},
		{"Python rules swapped", map[string]string{"lexers/pygments/ruff.toml": "[lint]\nselect = [\"E\"]\nignore = [\"RUF012\", \"E501\"]\n"}, []string{"lint ruff.toml E501", "lint ruff.toml F"}},
		{"a Biome rule off, and the preset gone", map[string]string{"biome.json": `{"linter": {"rules": {"style": {"useConst": "off", "noVar": {"level": "off"}}}}}`}, []string{"lint biome.json noVar", "lint biome.json recommended"}},
		{"the Biome linter off", map[string]string{"biome.json": `{"linter": {"enabled": false, "rules": {"preset": "recommended"}}}`}, []string{"lint biome.json linter"}},
		{"a file left out of Biome", map[string]string{"biome.json": `{"files": {"includes": ["!site"]}, "linter": {"rules": {"preset": "recommended"}}}`}, []string{"lint biome.json !site"}},
		{"a linter config deleted", map[string]string{"staticcheck.conf": ""}, []string{"lint staticcheck.conf all"}},
		{"a Biome suppression", map[string]string{"x.ts": "// biome-ignore lint: no\n"}, []string{"suppression biome-ignore"}},
		{"a loosening with a reason", map[string]string{
			floorsFile:  "internal/lint 99.6\ninternal/format 100\n",
			allowedFile: "coverage internal/lint: dead branch kept for the next release\n",
		}, nil},
		{"an allowance without a reason", map[string]string{
			floorsFile:  "internal/lint 99.6\ninternal/format 100\n",
			allowedFile: "coverage internal/lint:\n",
		}, []string{"coverage internal/lint"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, base())
			write(t, dir, c.change)
			var out, errs strings.Builder
			status := run([]string{"--root", dir}, &out, &errs)
			var got []string
			for _, m := range regexp.MustCompile(`(?m)^FAIL (.+?): `).FindAllStringSubmatch(errs.String(), -1) {
				got = append(got, m[1])
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("faults %q, want %q\n%s", got, c.want, errs.String())
			}
			if want := min(len(c.want), 1); status != want {
				t.Errorf("status %d, want %d\n%s", status, want, errs.String())
			}
		})
	}
}

// An allowance covers the branch that adds it, not every later one.
func TestAllowanceInTheBaseIsSpent(t *testing.T) {
	files := base()
	files[allowedFile] = "coverage internal/lint: last year's reason\n"
	dir := repo(t, files)
	write(t, dir, map[string]string{floorsFile: "internal/lint 90\ninternal/format 100\n"})
	var out, errs strings.Builder
	if status := run([]string{"--root", dir}, &out, &errs); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
}

func TestFirstRunHasNothingToCompare(t *testing.T) {
	dir := repo(t, map[string]string{"README.md": "x\n"})
	write(t, dir, base())
	git(t, dir, "rm", "-q", "--cached", "README.md")
	write(t, dir, map[string]string{"a_test.go": "package a\n"})
	var out, errs strings.Builder
	if status := run([]string{"--root", dir}, &out, &errs); status != 0 {
		t.Errorf("status %d, want 0\n%s", status, errs.String())
	}
}

func TestNoBaseIsAFailure(t *testing.T) {
	dir := repo(t, base())
	git(t, dir, "update-ref", "-d", "refs/remotes/origin/master")
	var out, errs strings.Builder
	if status := run([]string{"--root", dir}, &out, &errs); status != 2 || !strings.Contains(errs.String(), "git fetch origin master") {
		t.Errorf("status %d\n%s", status, errs.String())
	}
}

// The check cannot see its own removal, so this test does.
func TestVerifyRunsTheRatchet(t *testing.T) {
	text, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(verifyGates(string(text)), "ratchet") {
		t.Error("`make verify` does not run the gate ratchet")
	}
}

// A page that left the list of pages to do does not come back, and once the list
// is on the base branch, no page joins it. Until then a new page may.
func TestPagesToDo(t *testing.T) {
	const before = "# pages\na.md\nb.md#one\nc.md\n"
	const key = "page to do "
	for _, tt := range []struct {
		name   string
		inBase bool     // the list is on the base branch
		lists  []string // the list in each commit of the branch, then in the working tree
		want   []string
	}{
		{"shorter, and in another order", true, []string{"c.md\na.md\n"}, nil},
		{"gone", true, []string{""}, nil},
		{"longer", true, []string{before + "d.md\n"}, []string{key + "d.md"}},
		{"back after a commit", true, []string{"c.md\n", before}, []string{key + "a.md", key + "b.md#one"}},
		{"a new list, and a page more", false, []string{before, before + "d.md\n"}, nil},
		{"a new list, moved lines", false, []string{before, "# x\nc.md\nb.md#one\na.md\n"}, nil},
		{"a new list, a page back", false, []string{before, "a.md\n", "a.md\nc.md\n"}, []string{key + "c.md"}},
		{"a new list, taken off in two commits", false, []string{before, "a.md\nc.md\n", "a.md\n", before}, []string{key + "b.md#one", key + "c.md"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := base()
			if tt.inBase {
				files[todo.Path] = before
			}
			dir := repo(t, files)
			for i, list := range tt.lists {
				write(t, dir, map[string]string{todo.Path: strings.ReplaceAll(list, "\n", "\r\n")})
				if i < len(tt.lists)-1 {
					commit(t, dir)
				}
			}
			if got := failedKeys(t, dir); !slices.Equal(got, tt.want) {
				t.Errorf("faults %q, want %q", got, tt.want)
			}
		})
	}
}

// Two branches take pages off, and the merge brings one back.
func TestPageToDoBackInAMerge(t *testing.T) {
	dir := repo(t, base())
	list := func(text string) {
		write(t, dir, map[string]string{todo.Path: text})
		commit(t, dir)
	}
	list("a.md\nb.md\nc.md\n")
	git(t, dir, "branch", "other")
	list("b.md\nc.md\n")
	git(t, dir, "checkout", "-q", "other")
	list("a.md\nb.md\n")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "merge", "-q", "-s", "ours", "--no-edit", "-")
	if got, want := failedKeys(t, dir), []string{"page to do a.md"}; !slices.Equal(got, want) {
		t.Errorf("faults %q, want %q", got, want)
	}
}

func commit(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "-m", "next")
}

// failedKeys runs the check and returns the key of each fault.
func failedKeys(t *testing.T, dir string) []string {
	t.Helper()
	var out, errs strings.Builder
	if status := run([]string{"--root", dir}, &out, &errs); status == 2 {
		t.Fatal(errs.String())
	}
	var keys []string
	for _, m := range regexp.MustCompile(`(?m)^FAIL (.+?): `).FindAllStringSubmatch(errs.String(), -1) {
		keys = append(keys, m[1])
	}
	return keys
}
