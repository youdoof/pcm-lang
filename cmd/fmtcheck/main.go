// Command fmtcheck checks pcm-fmt against whole scripts.
//
// Usage:
//
//	fmtcheck --fmt /path/to/pcm-fmt --lint /path/to/pcm-lint
//	         [--pairs tools/fmt-corpus] [DIR-or-FILE...]
//
// Under --pairs, every NAME.before.pcm must format to exactly the bytes of the
// NAME.after.pcm beside it. Two further checks need no expected file, so they
// run on every "before" and on every script the arguments name (.pcm and
// .para files below a directory): formatting the output again changes
// nothing, and pcm-lint, with both opt-in analyses, reports the same lines,
// kinds and check names before and after. Wording is left out, because a
// message may quote text whose spacing changed.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	fixtureHeader = "// lint-only fragment: pcm-fmt fixture, not a runnable PCM script."
	beforeSuffix  = ".before.pcm"
	afterSuffix   = ".after.pcm"
)

// toolset holds the two tools under check, each a function from a script's
// bytes to what the tool prints on standard output.
type toolset struct {
	format func(script []byte) ([]byte, error)
	lint   func(script []byte) (string, error)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("fmtcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	fmtExe := flags.String("fmt", "", "pcm-fmt executable to run")
	lintExe := flags.String("lint", "", "pcm-lint executable to run")
	pairs := flags.String("pairs", "", "directory of before-and-after pairs")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *fmtExe == "" || *lintExe == "" || *pairs == "" && flags.NArg() == 0 {
		fmt.Fprintln(stderr, "fmtcheck: --fmt, --lint and something to check are required")
		return 2
	}
	tools := toolset{format: formatWith(*fmtExe), lint: lintWith(*lintExe)}

	passed, failed := 0, 0
	report := func(path string, problems []string) {
		if len(problems) == 0 {
			passed++
			fmt.Fprintf(stdout, "PASS %s\n", path)
			return
		}
		failed++
		fmt.Fprintf(stderr, "FAIL %s:\n", path)
		for _, problem := range problems {
			fmt.Fprintf(stderr, "  %s\n", problem)
		}
	}

	if *pairs != "" {
		befores, err := collect([]string{*pairs}, isBefore)
		if err != nil {
			fmt.Fprintf(stderr, "fmtcheck: %v\n", err)
			return 1
		}
		for _, path := range befores {
			report(path, checkPair(path, tools))
		}
	}
	if flags.NArg() > 0 {
		scripts, err := collect(flags.Args(), isScript)
		if err != nil {
			fmt.Fprintf(stderr, "fmtcheck: %v\n", err)
			return 1
		}
		for _, path := range scripts {
			data, err := os.ReadFile(path)
			if err != nil {
				report(path, []string{err.Error()})
				continue
			}
			report(path, checkScript(data, tools))
		}
	}

	fmt.Fprintf(stdout, "Passed %d formatted scripts.\n", passed)
	if failed > 0 {
		fmt.Fprintf(stderr, "FAILED %d formatted scripts.\n", failed)
		return 1
	}
	return 0
}

func isBefore(name string) bool { return strings.HasSuffix(name, beforeSuffix) }

func isScript(name string) bool {
	return strings.HasSuffix(name, ".pcm") || strings.HasSuffix(name, ".para")
}

// collect expands directories into the files below them whose name is
// wanted, sorted. Finding none is an error.
func collect(paths []string, wanted func(string) bool) ([]string, error) {
	var files []string
	for _, path := range paths {
		err := filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && (name == path || wanted(name)) {
				files = append(files, name)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("nothing to check under %s", strings.Join(paths, ", "))
	}
	slices.Sort(files)
	return files, nil
}

func checkPair(beforePath string, tools toolset) []string {
	before, err := os.ReadFile(beforePath)
	if err != nil {
		return []string{err.Error()}
	}
	if !bytes.HasPrefix(bytes.TrimPrefix(before, []byte("\xef\xbb\xbf")), []byte(fixtureHeader)) {
		return []string{fmt.Sprintf("line 1: missing header %q", fixtureHeader)}
	}
	afterPath := strings.TrimSuffix(beforePath, beforeSuffix) + afterSuffix
	want, err := os.ReadFile(afterPath)
	if err != nil {
		return []string{fmt.Sprintf("no %s beside it", filepath.Base(afterPath))}
	}
	got, err := tools.format(before)
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	if !bytes.Equal(got, want) {
		problems = append(problems, "output: "+firstDifference(string(want), string(got)))
	}
	return append(problems, checkScript(before, tools)...)
}

// firstDifference describes the first line where two different texts differ.
func firstDifference(want, got string) string {
	wants, gots := strings.SplitAfter(want, "\n"), strings.SplitAfter(got, "\n")
	for i := 0; ; i++ {
		var w, g string
		if i < len(wants) {
			w = wants[i]
		}
		if i < len(gots) {
			g = gots[i]
		}
		if w != g {
			return fmt.Sprintf("line %d: expected %q, actual %q", i+1, w, g)
		}
	}
}

func checkScript(before []byte, tools toolset) []string {
	after, err := tools.format(before)
	if err != nil {
		return []string{err.Error()}
	}
	again, err := tools.format(after)
	if err != nil {
		return []string{"formatting the output again: " + err.Error()}
	}
	var problems []string
	if !bytes.Equal(again, after) {
		problems = append(problems, "formatting the output again changes it")
	}
	old, err := findings(before, tools)
	if err != nil {
		return append(problems, err.Error())
	}
	new, err := findings(after, tools)
	if err != nil {
		return append(problems, err.Error())
	}
	for _, finding := range without(old, new) {
		problems = append(problems, "pcm-lint no longer reports: "+finding)
	}
	for _, finding := range without(new, old) {
		problems = append(problems, "pcm-lint newly reports: "+finding)
	}
	return problems
}

var (
	// findingRe reads the linter's "path:line: kind: message [check]" lines,
	// noteRe its notes on what an analysis skipped, which are no findings.
	findingRe = regexp.MustCompile(`^[^:]*:(\d+): (error|warning|advisory): .* (\[[a-z0-9-]+\])$`)
	noteRe    = regexp.MustCompile(`^[^:]*: note: `)
)

// findings lints a script and returns each finding as "line: kind [check]".
func findings(script []byte, tools toolset) ([]string, error) {
	output, err := tools.lint(script)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
		if match := findingRe.FindStringSubmatch(line); match != nil {
			found = append(found, fmt.Sprintf("%s: %s %s", match[1], match[2], match[3]))
		} else if line != "" && !noteRe.MatchString(line) {
			return nil, fmt.Errorf("unrecognized pcm-lint output %q", line)
		}
	}
	return found, nil
}

// without returns the entries of list that others lacks, counting repeats.
func without(list, others []string) []string {
	left := slices.Clone(others)
	var missing []string
	for _, entry := range list {
		if i := slices.Index(left, entry); i >= 0 {
			left = slices.Delete(left, i, i+1)
		} else {
			missing = append(missing, entry)
		}
	}
	return missing
}

func formatWith(exe string) func([]byte) ([]byte, error) {
	return func(script []byte) ([]byte, error) {
		cmd := exec.Command(exe, "-")
		cmd.Stdin = bytes.NewReader(script)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("pcm-fmt: %v: %s", err, strings.TrimSpace(stderr.String()))
		}
		return out, nil
	}
}

func lintWith(exe string) func([]byte) (string, error) {
	return func(script []byte) (string, error) {
		dir, err := os.MkdirTemp("", "fmtcheck-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		if err := os.WriteFile(filepath.Join(dir, "script"), script, 0o644); err != nil {
			return "", err
		}
		cmd := exec.Command(exe, "--external-params", "--extra-warnings", "script")
		cmd.Dir = dir
		out, err := cmd.Output()
		// Status 1 says that an error finding was printed.
		var exitErr *exec.ExitError
		if err != nil && !(errors.As(err, &exitErr) && exitErr.ExitCode() == 1) {
			return "", fmt.Errorf("pcm-lint: %v", err)
		}
		return string(out), nil
	}
}
