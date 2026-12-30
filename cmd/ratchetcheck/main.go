// Command ratchetcheck fails when a gate is looser than on the base branch.
//
// Usage:
//
//	ratchetcheck [--root DIR] [--base REF]
//
// It compares the working tree, untracked files included, with the commit where
// the branch left REF, origin/master by default. Looser means:
//
//   - a floor in tools/ratchet/coverage-floors.txt is lower or gone
//   - a gate is gone from the target verify in the Makefile
//   - an option in a tsconfig.json that was on is off, skipLibCheck is on, or a
//     folder is no longer included
//   - a workflow no longer runs a make target or a Go check that it ran
//   - the settings of a linter or of mypy turn off a rule, or leave out a file, that they did
//     not before, or no longer turn on a set of rules
//   - there are more suppressions of one kind, such as skipped tests
//   - tools/ratchet/pages-to-do.txt names a page that a commit of the branch took
//     off it, or, when REF has the list, one that it did not name there
//
// It does not see a loosening inside a gate, such as a case deleted from a test.
//
// Each failure names a key. To loosen a gate on purpose, with the maintainer's
// approval, add the line "KEY: the reason" to tools/ratchet/allowed.txt. A line
// counts only until it is on the base branch, so it never covers a later change.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"pcm-lang/internal/todo"
)

const (
	floorsFile  = "tools/ratchet/coverage-floors.txt"
	allowedFile = "tools/ratchet/allowed.txt"
)

var tsconfigFiles = []string{"editors/vscode/tsconfig.json", "site/tsconfig.json", "site/test/tsconfig.json"}

var workflowFiles = []string{".github/workflows/ci.yml", ".github/workflows/release.yml"}

// suppressions are the ways to silence a gate. Each pattern is a POSIX extended
// expression for git grep, and matches only its own kind.
var suppressions = []struct{ name, pattern string }{
	{"skip", `\.(Skip|Skipf|SkipNow|skip|todo|skipIf|skipUnless|skipTest)\(|[{,] *(skip|todo):`},
	{"nolint", `nolint|lint:ignore`},
	{"@ts-ignore", `@ts-(ignore|expect-error|nocheck)`},
	{"biome-ignore", `biome-ignore`},
	{"as any", `as any[^a-z ]`},
	{"eslint-disable", `eslint-disable`},
	{"python", `type: ignore|noqa`},
	{"shellcheck", `shellcheck disable`},
	{"continue-on-error", `continue-on-error: *[^f ]`},
}

// linters are the settings of the linters. The first group of off matches what a
// file turns off, and that of on what it turns on.
var linters = []struct {
	file    string
	off, on *regexp.Regexp
}{
	{"staticcheck.conf", regexp.MustCompile(`"(-[A-Z]+[0-9*]*)"`), regexp.MustCompile(`"([a-zA-Z][A-Z0-9a-z*]*)"`)},
	{".shellcheckrc", regexp.MustCompile(`(SC[0-9]+|disable=all)`), nil},
	{"lexers/pygments/ruff.toml", listRe("(?:extend-)?(?:ignore|exclude)|per-file-ignores"), listRe("(?:extend-)?select")},
	{"lexers/pygments/mypy.ini", regexp.MustCompile(`(?m)^(ignore_\w+|allow_\w+|disable_error_code|exclude|follow_imports)\b`), regexp.MustCompile(`(?m)^(strict) *= *true`)},
	{"biome.json", regexp.MustCompile(`"(\w+)": *(?:"off"|\{ *"(?:enabled": *false|level": *"off"))|"(![^"]+)"`), regexp.MustCompile(`"preset": *"(\w+)"`)},
}

// listRe matches the TOML lists whose key matches key.
func listRe(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^(?:` + key + `) *= *\[([^\]]*)\]`)
}

// sources are the files searched for suppressions. This command names them all.
var sources = []string{"*.go", "*.ts", "*.js", "*.py", "*.sh", "*.yml", ":!cmd/ratchetcheck"}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// fault is one loosened gate.
type fault struct{ key, message string }

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("ratchetcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "the repository")
	ref := flags.String("base", "origin/master", "the branch to compare with")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	t := tree{root: *root}
	base, err := t.git("merge-base", "HEAD", *ref)
	if err != nil {
		fmt.Fprintf(stderr, "ratchetcheck: no common commit with %s to compare with. Run `git fetch origin master`; in CI, check out with fetch-depth: 0.\n%v\n", *ref, err)
		return 2
	}
	t.base = strings.TrimSpace(base)

	faults, err := t.faults()
	if err != nil {
		fmt.Fprintf(stderr, "ratchetcheck: %v\n", err)
		return 2
	}
	before, after, err := t.both(allowedFile)
	if err != nil {
		fmt.Fprintf(stderr, "ratchetcheck: %v\n", err)
		return 2
	}
	spent, allowed := allowances(before), allowances(after)
	failed := 0
	for _, f := range faults {
		if allowed[f.key] > spent[f.key] {
			fmt.Fprintf(stdout, "allowed %s: %s\n", f.key, f.message)
			continue
		}
		fmt.Fprintf(stderr, "FAIL %s: %s\n", f.key, f.message)
		failed++
	}
	if failed > 0 {
		fmt.Fprintf(stderr, "Fix the code and restore the gate. Only with the maintainer's approval, add \"KEY: the reason\" to %s.\n", allowedFile)
		return 1
	}
	fmt.Fprintf(stdout, "ratchet: no gate is looser than at %.7s.\n", t.base)
	return 0
}

// tree reads files from the working tree and from the base commit.
type tree struct{ root, base string }

func (t tree) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = t.root
	out, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		return string(out), fmt.Errorf("git %s: %w: %s", args[0], err, exit.Stderr)
	}
	return string(out), err
}

// both returns a file at the base and in the working tree, empty where missing.
func (t tree) both(name string) (before, after string, err error) {
	listed, err := t.git("ls-tree", "--name-only", t.base, "--", name)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(listed) != "" {
		if before, err = t.git("show", t.base+":"+name); err != nil {
			return "", "", err
		}
	}
	data, err := os.ReadFile(filepath.Join(t.root, filepath.FromSlash(name)))
	if err != nil && !os.IsNotExist(err) {
		return "", "", err
	}
	return before, string(data), nil
}

func (t tree) faults() ([]fault, error) {
	var faults []fault
	add := func(key, format string, args ...any) {
		faults = append(faults, fault{key, fmt.Sprintf(format, args...)})
	}

	before, after, err := t.both(floorsFile)
	if err != nil {
		return nil, err
	}
	old, err := floors(before)
	if err != nil {
		return nil, fmt.Errorf("%s at the base: %w", floorsFile, err)
	}
	now, err := floors(after)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", floorsFile, err)
	}
	for _, pkg := range slices.Sorted(maps.Keys(old)) {
		if floor, ok := now[pkg]; !ok {
			add("coverage "+pkg, "its floor of %v%% is gone from %s.", old[pkg], floorsFile)
		} else if floor < old[pkg] {
			add("coverage "+pkg, "its floor fell from %v%% to %v%%.", old[pkg], floor)
		}
	}

	if before, after, err = t.both("Makefile"); err != nil {
		return nil, err
	}
	gates := verifyGates(after)
	for _, gate := range verifyGates(before) {
		if !slices.Contains(gates, gate) {
			add("verify "+gate, "`make verify` no longer runs it.")
		}
	}

	for _, name := range tsconfigFiles {
		if before, after, err = t.both(name); err != nil {
			return nil, err
		}
		was, err := readTSConfig(before)
		if err != nil {
			return nil, fmt.Errorf("%s at the base: %w", name, err)
		}
		is, err := readTSConfig(after)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		key := "tsconfig " + path.Dir(name) + " "
		const skipLib = "skipLibCheck" // the one option that loosens when it is on
		for _, option := range slices.Sorted(maps.Keys(was.Options)) {
			if option != skipLib && was.Options[option] == true && is.Options[option] != true {
				add(key+option, "it was on in %s.", name)
			}
		}
		if before != "" && was.Options[skipLib] != true && is.Options[skipLib] == true {
			add(key+skipLib, "it was off in %s.", name)
		}
		for _, folder := range was.Include {
			if !slices.Contains(is.Include, folder) {
				add(key+"include "+folder, "%s no longer covers it.", name)
			}
		}
	}

	for _, name := range workflowFiles {
		if before, after, err = t.both(name); err != nil {
			return nil, err
		}
		commands := workflowChecks(after)
		for _, command := range workflowChecks(before) {
			if !slices.Contains(commands, command) {
				add("ci "+path.Base(name)+" "+command, "%s no longer runs it.", name)
			}
		}
	}

	for _, l := range linters {
		if before, after, err = t.both(l.file); err != nil {
			return nil, err
		}
		if before == "" {
			continue // a new linter
		}
		name := path.Base(l.file)
		for _, setting := range settings(l.off, after) {
			if !slices.Contains(settings(l.off, before), setting) {
				add("lint "+name+" "+setting, "%s turns it off, and did not before.", l.file)
			}
		}
		for _, setting := range settings(l.on, before) {
			if !slices.Contains(settings(l.on, after), setting) {
				add("lint "+name+" "+setting, "%s no longer turns it on.", l.file)
			}
		}
	}

	for _, s := range suppressions {
		was, err := t.count(s.pattern, true)
		if err != nil {
			return nil, err
		}
		is, err := t.count(s.pattern, false)
		if err != nil {
			return nil, err
		}
		if is > was {
			add("suppression "+s.name, "there are %d, and there were %d. Find them with: git grep --untracked -nE '%s'", is, was, s.pattern)
		}
	}

	pages, err := t.pagesBack()
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		add("page to do "+page, "it is on %s again, or new there, so its checks are off. Delete the line and repair the page.", todo.Path)
	}
	return faults, nil
}

// pagesBack returns the entries that the list of pages to do must not hold.
func (t tree) pagesBack() ([]string, error) {
	before, after, err := t.both(todo.Path)
	if err != nil {
		return nil, err
	}
	// Merges have no diff of their own here. Each line that a branch took off
	// stands in the commit that did so, and --full-history shows it although the
	// merge undid it.
	log, err := t.git("log", "--full-history", "--format=%x00", "-p", "-U0", "--no-ext-diff", "--no-color", t.base+"..HEAD", "--", todo.Path)
	if err != nil {
		return nil, err
	}
	takenOff := map[string]bool{}
	for _, commit := range strings.Split(log, "\x00") {
		_, hunks, _ := strings.Cut(commit, "\n@@")
		var minus, plus strings.Builder
		for _, line := range strings.Split(hunks, "\n") {
			if text, ok := strings.CutPrefix(line, "-"); ok {
				minus.WriteString(text + "\n")
			} else if text, ok := strings.CutPrefix(line, "+"); ok {
				plus.WriteString(text + "\n")
			}
		}
		moved, _ := todo.Entries(plus.String())
		gone, _ := todo.Entries(minus.String())
		for _, entry := range gone {
			if !slices.Contains(moved, entry) {
				takenOff[entry] = true
			}
		}
	}
	old, _ := todo.Entries(before)
	now, _ := todo.Entries(after)
	var back []string
	for _, entry := range now {
		if takenOff[entry] || before != "" && !slices.Contains(old, entry) {
			back = append(back, entry)
		}
	}
	return back, nil
}

// settings returns what the groups of re match in text, comments left out. A
// group that holds a list counts as its items.
func settings(re *regexp.Regexp, text string) []string {
	if re == nil {
		return nil
	}
	text = commentRe.ReplaceAllString(text, "")
	var found []string
	for _, match := range re.FindAllStringSubmatch(text, -1) {
		for _, item := range strings.Split(strings.Join(match[1:], ""), ",") {
			if item = strings.Trim(item, " \t\r\n\""); item != "" {
				found = append(found, item)
			}
		}
	}
	return found
}

var commentRe = regexp.MustCompile(`(?m)^\s*#.*$`)

// count returns how often pattern occurs in sources.
func (t tree) count(pattern string, atBase bool) (int, error) {
	args := []string{"grep", "-I", "-h", "-o", "-E", "-e", pattern}
	if atBase {
		args = append(args, t.base)
	} else {
		args = append(args, "--untracked")
	}
	out, err := t.git(append(append(args, "--"), sources...)...)
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) { // 1: no match
		return 0, err
	}
	return strings.Count(out, "\n"), nil
}

// floors reads lines of the form "PACKAGE PERCENT"; # starts a comment line.
func floors(text string) (map[string]float64, error) {
	floors := map[string]float64{}
	for i, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("line %d: want PACKAGE PERCENT", i+1)
		}
		floor, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		floors[fields[0]] = floor
	}
	return floors, nil
}

var verifyRe = regexp.MustCompile(`(?m)^verify:(.*)$`)

// verifyGates returns the prerequisites of the target verify.
func verifyGates(makefile string) []string {
	if m := verifyRe.FindStringSubmatch(makefile); m != nil {
		return strings.Fields(m[1])
	}
	return nil
}

type tsconfig struct {
	Options map[string]any `json:"compilerOptions"`
	Include []string       `json:"include"`
}

func readTSConfig(text string) (tsconfig, error) {
	var config tsconfig
	if text == "" {
		return config, nil
	}
	return config, json.Unmarshal([]byte(text), &config)
}

var checkRe = regexp.MustCompile(`make [a-z][a-z-]*|go test|go run \./cmd/[a-z]+`)

// workflowChecks returns the make targets and Go checks a workflow runs.
func workflowChecks(text string) []string {
	var checks []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		for _, check := range checkRe.FindAllString(line, -1) {
			if !slices.Contains(checks, check) {
				checks = append(checks, check)
			}
		}
	}
	return checks
}

// allowances counts the lines "KEY: reason" for each key. A line without a
// reason does not count.
func allowances(text string) map[string]int {
	counts := map[string]int{}
	for _, line := range strings.Split(text, "\n") {
		key, reason, _ := strings.Cut(line, ": ")
		if !strings.HasPrefix(line, "#") && strings.TrimSpace(reason) != "" {
			counts[key]++
		}
	}
	return counts
}
