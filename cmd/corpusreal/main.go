// Command corpusreal diffs pcm-lint against the machine-local real-world
// corpus manifest.
//
// Usage:
//
//	corpusreal --exe /path/to/pcm-lint --manifest .scratch/corpus/manifest.json
//
// The manifest lists every script in the local corpus, the findings each one
// is expected to draw, and (for a clean file) an explicit empty expectation.
// The corpus and its manifest are Git-ignored: they are evidence, never
// fixtures. This command is a drift report, not a gate; it is deliberately not
// part of `make verify`.
//
// A script drifts when it draws a finding the manifest does not predict, when
// an expected finding stops firing, when the exit status changes, or when a
// .para file in the corpus is missing from the manifest. Each direction is
// reported separately so a rule change and a new script are distinguishable.
package main

import (
	"bytes"
	"encoding/json"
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

// manifest is the on-disk expectation file. Paths are relative to the
// manifest's directory (or --dir) and are always fed to pcm-lint as written,
// so the linter's own "path:LINE: kind: message" prefix matches.
type manifest struct {
	Files []fileExpectation `json:"files"`
}

type fileExpectation struct {
	Path      string        `json:"path"`
	Flags     []string      `json:"flags,omitempty"`
	Note      string        `json:"note,omitempty"`
	Synthetic string        `json:"synthetic,omitempty"`
	Expect    []expectation `json:"expect"`
}

type expectation struct {
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type finding struct {
	Line    int
	Kind    string
	Message string
}

type diagnostic struct {
	stdout string
	stderr string
	code   int
	err    error
}

type lintRunner func(exe, dir string, args []string) diagnostic

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("corpusreal", flag.ContinueOnError)
	flags.SetOutput(stderr)
	exe := flags.String("exe", "", "pcm-lint executable to run")
	manifestPath := flags.String("manifest", filepath.Join(".scratch", "corpus", "manifest.json"), "corpus manifest to read")
	dir := flags.String("dir", "", "corpus directory (default: the manifest's directory)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *exe == "" {
		fmt.Fprintln(stderr, "corpusreal: --exe is required")
		return 2
	}
	if *dir == "" {
		*dir = filepath.Dir(*manifestPath)
	}

	m, problems := readManifest(*manifestPath)
	if len(problems) > 0 {
		for _, problem := range problems {
			fmt.Fprintf(stderr, "corpusreal: manifest: %s\n", problem)
		}
		return 2
	}

	byPath := make(map[string]fileExpectation, len(m.Files))
	for _, file := range m.Files {
		byPath[file.Path] = file
	}

	unmanifested, err := unmanifestedScripts(*dir, byPath)
	if err != nil {
		fmt.Fprintf(stderr, "corpusreal: %v\n", err)
		return 2
	}

	matched, drifted := 0, 0
	for _, file := range m.Files {
		problems := checkFile(*exe, *dir, file, execRunner)
		if len(problems) == 0 {
			matched++
			if len(file.Expect) == 0 {
				fmt.Fprintf(stdout, "CLEAN %s\n", file.Path)
			} else {
				fmt.Fprintf(stdout, "MATCH %s (%d findings)\n", file.Path, len(file.Expect))
			}
			continue
		}
		drifted++
		fmt.Fprintf(stdout, "DRIFT %s\n", file.Path)
		for _, problem := range problems {
			fmt.Fprintf(stdout, "  %s\n", problem)
		}
	}
	for _, path := range unmanifested {
		drifted++
		fmt.Fprintf(stdout, "UNMANIFESTED %s (add it to the manifest with its expected findings)\n", path)
	}

	fmt.Fprintf(stdout, "Summary: %d manifest scripts, %d matched, %d drifted, %d unmanifested.\n",
		len(m.Files), matched, drifted-len(unmanifested), len(unmanifested))
	if drifted > 0 {
		return 1
	}
	return 0
}

func readManifest(path string) (manifest, []string) {
	var m manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return m, []string{err.Error()}
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, []string{fmt.Sprintf("%s: %v", path, err)}
	}
	var problems []string
	seen := make(map[string]bool)
	for i, file := range m.Files {
		if file.Path == "" {
			problems = append(problems, fmt.Sprintf("file %d: empty path", i+1))
			continue
		}
		if !filepath.IsLocal(file.Path) {
			problems = append(problems, fmt.Sprintf("%s: path must be relative to the corpus directory", file.Path))
		}
		if seen[file.Path] {
			problems = append(problems, fmt.Sprintf("%s: listed more than once", file.Path))
		}
		seen[file.Path] = true
		for _, flag := range file.Flags {
			if !knownFlag(flag) {
				problems = append(problems, fmt.Sprintf("%s: unknown flag %q", file.Path, flag))
			}
		}
		for j, exp := range file.Expect {
			switch {
			case exp.Line < 1:
				problems = append(problems, fmt.Sprintf("%s: expectation %d: line must be positive", file.Path, j+1))
			case exp.Kind != "error" && exp.Kind != "warning" && exp.Kind != "advisory":
				problems = append(problems, fmt.Sprintf("%s: expectation %d: kind %q is not error, warning, or advisory", file.Path, j+1, exp.Kind))
			case exp.Message == "":
				problems = append(problems, fmt.Sprintf("%s: expectation %d: empty message", file.Path, j+1))
			}
		}
	}
	return m, problems
}

func knownFlag(flag string) bool {
	switch flag {
	case "-e", "--external-params", "-x", "--extra-warnings":
		return true
	}
	return false
}

// unmanifestedScripts lists .para files in the corpus directory that the
// manifest does not name, so a newly harvested script cannot be silently
// ignored.
func unmanifestedScripts(dir string, listed map[string]fileExpectation) ([]string, error) {
	var missing []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".para") {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if _, ok := listed[rel]; !ok {
			missing = append(missing, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(missing)
	return missing, nil
}

func execRunner(exe, dir string, args []string) diagnostic {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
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

func checkFile(exe, dir string, file fileExpectation, runLint lintRunner) []string {
	args := append([]string(nil), file.Flags...)
	args = append(args, file.Path)
	result := runLint(exe, dir, args)
	if result.err != nil {
		return []string{fmt.Sprintf("running %s: %v", exe, result.err)}
	}

	actual, problems := parseFindings(file.Path, result.stdout)
	if result.stderr != "" {
		problems = append(problems, fmt.Sprintf("unexpected stderr: %q", strings.TrimSpace(result.stderr)))
	}
	wantCode := expectedExit(file.Expect)
	switch {
	case result.code == 2:
		problems = append(problems, "exit status 2: usage or input failure")
	case result.code != wantCode:
		problems = append(problems, fmt.Sprintf("exit status %d, want %d", result.code, wantCode))
	}
	return append(problems, diff(file.Expect, actual)...)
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
// harness problem: the script's own output must be the only output.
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
		switch parts[1] {
		case "error", "warning", "advisory":
		default:
			problems = append(problems, fmt.Sprintf("finding line %q names kind %q", line, parts[1]))
			continue
		}
		findings = append(findings, finding{Line: lineNumber, Kind: parts[1], Message: parts[2]})
	}
	return findings, problems
}

// diff matches expectations to findings as multisets. Every unmatched side is
// reported separately: an unexpected finding, or a missing expected finding.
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
