// Command corpuscheck checks the committed lint-only corpus against pcm-lint.
//
// Usage:
//
//	corpuscheck --exe /path/to/pcm-lint [DIR-or-FILE...]
//
// Every .pcm file under the given directories is a lint-only fragment. Its
// first line must be the fragment header. "// expect:" comment lines pin
// findings by physical line, kind, and exact message; "// expect: none" pins
// a silent fragment. "// flags:" selects the linter options for that one
// fragment, so default-silent checks can be exercised with their opt-in flag.
// A fragment fails on an unexpected finding, a missing expected finding, a
// malformed annotation, a wrong exit status, or unexpected stderr.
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
	"sort"
	"strconv"
	"strings"
)

const (
	fragmentHeader = "// lint-only fragment: pcm-lint fixture, not a runnable PCM script."
	expectPrefix   = "// expect: "
	flagsPrefix    = "// flags: "
)

type expectation struct {
	Line    int
	Kind    string
	Message string
}

type fragment struct {
	path       string
	flags      []string
	expect     []expectation
	expectNone bool
}

type finding struct {
	Line    int
	Kind    string
	Message string
}

// diagnostic is one linter run: captured streams and the process exit status.
// err is non-nil only when the executable could not be started or did not
// exit normally.
type diagnostic struct {
	stdout string
	stderr string
	code   int
	err    error
}

type lintRunner func(exe string, args []string) diagnostic

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("corpuscheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	exe := flags.String("exe", "", "pcm-lint executable to run")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *exe == "" {
		fmt.Fprintln(stderr, "corpuscheck: --exe is required")
		return 2
	}
	paths := flags.Args()
	if len(paths) == 0 {
		paths = []string{"tools/corpus"}
	}

	files, err := collectFragments(paths)
	if err != nil {
		fmt.Fprintf(stderr, "corpuscheck: %v\n", err)
		return 1
	}

	passed, failed := 0, 0
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			failed++
			fmt.Fprintf(stderr, "FAIL %s:\n  %v\n", path, err)
			continue
		}
		frag, problems := parseFragment(path, string(data))
		if len(problems) == 0 {
			problems = runFragment(*exe, frag, execRunner)
		}
		if len(problems) == 0 {
			passed++
			fmt.Fprintf(stdout, "PASS %s\n", path)
			continue
		}
		failed++
		fmt.Fprintf(stderr, "FAIL %s:\n", path)
		for _, problem := range problems {
			fmt.Fprintf(stderr, "  %s\n", problem)
		}
	}

	fmt.Fprintf(stdout, "Passed %d corpus fragments.\n", passed)
	if failed > 0 {
		fmt.Fprintf(stderr, "FAILED %d corpus fragments.\n", failed)
		return 1
	}
	return 0
}

// collectFragments expands the command-line paths into the fragment files to
// check. A directory contributes every .pcm file below it; an explicit file is
// checked whatever its name. The result is sorted so runs are reproducible.
func collectFragments(paths []string) ([]string, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, path)
			continue
		}
		err = filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && strings.HasSuffix(name, ".pcm") {
				files = append(files, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no .pcm fragments found under %s", strings.Join(paths, ", "))
	}
	sort.Strings(files)
	return files, nil
}

// parseFragment reads one fragment's header, per-run flags, and expectations.
// Every fragment must say what it expects: at least one expect line, or the
// explicit "expect: none" for a fragment that must stay silent.
func parseFragment(path, data string) (*fragment, []string) {
	frag := &fragment{path: path}
	var problems []string
	text := strings.ReplaceAll(data, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || lines[0] != fragmentHeader {
		problems = append(problems, fmt.Sprintf("line 1: missing header %q", fragmentHeader))
	}
	for i, line := range lines {
		lineNumber := i + 1
		switch {
		case strings.HasPrefix(line, expectPrefix):
			rest := strings.TrimPrefix(line, expectPrefix)
			if rest == "none" {
				if frag.expectNone {
					problems = append(problems, fmt.Sprintf("line %d: repeated \"expect: none\"", lineNumber))
				}
				frag.expectNone = true
				continue
			}
			exp, err := parseExpectation(rest)
			if err != nil {
				problems = append(problems, fmt.Sprintf("line %d: %v", lineNumber, err))
				continue
			}
			frag.expect = append(frag.expect, exp)
		case strings.HasPrefix(line, flagsPrefix):
			fragmentFlags, err := parseFlags(strings.TrimPrefix(line, flagsPrefix))
			if err != nil {
				problems = append(problems, fmt.Sprintf("line %d: %v", lineNumber, err))
				continue
			}
			frag.flags = fragmentFlags
		case strings.HasPrefix(strings.TrimSpace(line), "// expect:"), strings.HasPrefix(strings.TrimSpace(line), "// flags:"):
			if strings.TrimSpace(line) != line {
				problems = append(problems, fmt.Sprintf("line %d: annotations must start at column 1", lineNumber))
			} else {
				problems = append(problems, fmt.Sprintf("line %d: malformed annotation: put one space after the colon", lineNumber))
			}
		}
	}
	if frag.expectNone && len(frag.expect) > 0 {
		problems = append(problems, `"expect: none" and "expect: LINE: KIND: MESSAGE" cannot be combined`)
	}
	if !frag.expectNone && len(frag.expect) == 0 {
		problems = append(problems, `no expectation: write "// expect: none" for a silent fragment`)
	}
	return frag, problems
}

func parseExpectation(rest string) (expectation, error) {
	parts := strings.SplitN(rest, ": ", 3)
	if len(parts) != 3 {
		return expectation{}, errors.New(`want "LINE: KIND: MESSAGE"`)
	}
	line, err := strconv.Atoi(parts[0])
	if err != nil || line < 1 {
		return expectation{}, fmt.Errorf("line number %q is not a positive integer", parts[0])
	}
	kind := parts[1]
	switch kind {
	case "error", "warning", "advisory":
	default:
		return expectation{}, fmt.Errorf("kind %q is not error, warning, or advisory", kind)
	}
	if parts[2] == "" {
		return expectation{}, errors.New("message is empty")
	}
	return expectation{Line: line, Kind: kind, Message: parts[2]}, nil
}

// parseFlags maps a fragment's shorthand to canonical linter flags. Verbose is
// deliberately absent: coverage notes are not findings, so a verbose run would
// only add output this checker cannot pin.
func parseFlags(rest string) ([]string, error) {
	canonical := map[string]string{
		"-e":                "--external-params",
		"--external-params": "--external-params",
		"-x":                "--extra-warnings",
		"--extra-warnings":  "--extra-warnings",
	}
	seen := make(map[string]bool)
	var flags []string
	for _, field := range strings.Fields(rest) {
		name, ok := canonical[field]
		if !ok {
			return nil, fmt.Errorf("unknown flag %q (allowed: -e, --external-params, -x, --extra-warnings)", field)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		flags = append(flags, name)
	}
	if len(flags) == 0 {
		return nil, errors.New("flags annotation names no flags")
	}
	sort.Strings(flags)
	return flags, nil
}

func execRunner(exe string, args []string) diagnostic {
	cmd := exec.Command(exe, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := diagnostic{stdout: stdout.String(), stderr: stderr.String()}
	if err == nil {
		return result
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		result.err = err
		return result
	}
	result.code = exitErr.ExitCode()
	return result
}

func runFragment(exe string, frag *fragment, runLint lintRunner) []string {
	args := append([]string(nil), frag.flags...)
	args = append(args, frag.path)
	result := runLint(exe, args)
	if result.err != nil {
		return []string{fmt.Sprintf("running %s: %v", exe, result.err)}
	}

	actual, problems := parseFindings(frag.path, result.stdout)
	if result.stderr != "" {
		problems = append(problems, fmt.Sprintf("unexpected stderr: %q", strings.TrimSpace(result.stderr)))
	}
	wantCode := expectedExit(frag.expect)
	switch {
	case result.code == 2:
		problems = append(problems, "exit status 2: usage or input failure")
	case result.code != wantCode:
		problems = append(problems, fmt.Sprintf("exit status %d, want %d (only error findings give status 1)", result.code, wantCode))
	}
	return append(problems, diff(frag.expect, actual)...)
}

func expectedExit(expected []expectation) int {
	for _, exp := range expected {
		if exp.Kind == "error" {
			return 1
		}
	}
	return 0
}

// parseFindings reads the linter's "path:LINE: kind: message" lines. A line
// naming another path, or one that does not fit the finding format, is a
// harness problem: the fragment's own output must be the only output.
func parseFindings(path, stdout string) ([]finding, []string) {
	var findings []finding
	var problems []string
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		prefix := path + ":"
		if !strings.HasPrefix(line, prefix) {
			problems = append(problems, fmt.Sprintf("unrecognized output line %q", line))
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(line, prefix), ": ", 3)
		if len(parts) != 3 {
			problems = append(problems, fmt.Sprintf("malformed finding line %q", line))
			continue
		}
		lineNumber, err := strconv.Atoi(parts[0])
		if err != nil {
			problems = append(problems, fmt.Sprintf("malformed finding line %q", line))
			continue
		}
		kind := parts[1]
		switch kind {
		case "error", "warning", "advisory":
		default:
			problems = append(problems, fmt.Sprintf("finding line %q names kind %q", line, kind))
			continue
		}
		findings = append(findings, finding{Line: lineNumber, Kind: kind, Message: parts[2]})
	}
	return findings, problems
}

// diff matches expectations to findings as multisets. Every unmatched side is
// reported with the failure mode the corpus contract names: an unexpected
// finding, or a missing expected finding.
func diff(expected []expectation, actual []finding) []string {
	matched := make([]bool, len(expected))
	var problems []string
	for _, got := range actual {
		found := false
		for i, exp := range expected {
			if matched[i] || exp.Line != got.Line || exp.Kind != got.Kind || exp.Message != got.Message {
				continue
			}
			matched[i] = true
			found = true
			break
		}
		if !found {
			problems = append(problems, fmt.Sprintf("unexpected finding: line %d: %s: %s", got.Line, got.Kind, got.Message))
		}
	}
	for i, exp := range expected {
		if !matched[i] {
			problems = append(problems, fmt.Sprintf("missing expected finding: line %d: %s: %s", exp.Line, exp.Kind, exp.Message))
		}
	}
	return problems
}
