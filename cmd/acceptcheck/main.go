// Command acceptcheck runs a CLI acceptance suite against one executable:
// pcm-lint's by default, or pcm-fmt's with its manifest.
//
// Usage:
//
//	acceptcheck --exe /path/to/tool [--expect-version dev]
//	            [--manifest tools/acceptance/manifest.json]
//
// Each manifest case runs in a fresh run directory staged from the fixtures
// folder next to the manifest: the fixture root minus the stage-only folders,
// then the case's own stage folder copied flat on top. The placeholders
// {run_dir}, {p}, {version} and {guide_ref} are substituted in the arguments and in every
// expected string, and the host's per-OS override (expect_windows or
// expect_linux) replaces the fields it names. Exit status, stdout and stderr
// must match exactly, and the run must leave the staged files as they were,
// except those the case names in expect_files. Exits 0 only when every case passes.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// skipped lists the fixture folders that are staged only when a case names
// them, never as part of the root copy.
var skipped = map[string]struct{}{"missing": {}, "added": {}}

type manifest struct {
	Comment string       `json:"comment"`
	Cases   []acceptCase `json:"cases"`
}

type acceptCase struct {
	Name          string    `json:"name"`
	Args          []string  `json:"args"`
	Stage         string    `json:"stage"`
	Stdin         string    `json:"stdin"`
	Expect        outcome   `json:"expect"`
	ExpectWindows *override `json:"expect_windows"`
	ExpectLinux   *override `json:"expect_linux"`
	// ExpectFiles maps a path in the run directory, with forward slashes, to
	// what the run leaves in it.
	ExpectFiles map[string]string `json:"expect_files"`
}

// outcome is one process result: what a case expects or what a run produced.
type outcome struct {
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// override replaces only the fields it sets.
type override struct {
	Exit   *int    `json:"exit"`
	Stdout *string `json:"stdout"`
	Stderr *string `json:"stderr"`
}

// runner executes the tool with args and stdin in dir. err is non-nil only when the
// process could not be started or did not exit normally.
type runner func(dir string, args []string, stdin string) (outcome, error)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("acceptcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	exe := flags.String("exe", "", "executable to run")
	version := flags.String("expect-version", "dev", "version the executable reports: its release tag, or dev unstamped")
	manifestPath := flags.String("manifest", filepath.Join("tools", "acceptance", "manifest.json"), "acceptance manifest")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *exe == "" || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "acceptcheck: --exe is required and takes no positional arguments")
		return 2
	}
	abs, err := filepath.Abs(*exe)
	if err != nil {
		fmt.Fprintf(stderr, "acceptcheck: %v\n", err)
		return 1
	}
	digest, err := fileSHA256(abs)
	if err != nil {
		fmt.Fprintf(stderr, "acceptcheck: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "%s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(stdout, "SHA-256: %s\n", digest)
	return runSuite(*manifestPath, *version, execRunner(abs), stdout, stderr)
}

func runSuite(manifestPath, version string, runTool runner, stdout, stderr io.Writer) int {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fmt.Fprintf(stderr, "acceptcheck: %v\n", err)
		return 1
	}
	m, err := parseManifest(data)
	if err != nil {
		fmt.Fprintf(stderr, "acceptcheck: %s: %v\n", manifestPath, err)
		return 1
	}
	fixtures := filepath.Join(filepath.Dir(manifestPath), "fixtures")

	passed, failed := 0, 0
	for _, c := range m.Cases {
		got, problems, err := runCase(fixtures, c, version, runTool)
		if err != nil {
			problems = append(problems, err.Error())
		}
		if len(problems) == 0 {
			passed++
			fmt.Fprintf(stdout, "PASS %s: exit %d, stdout %q, stderr %q\n", c.Name, got.Exit, got.Stdout, got.Stderr)
			continue
		}
		failed++
		fmt.Fprintf(stderr, "FAIL %s:\n", c.Name)
		for _, problem := range problems {
			fmt.Fprintf(stderr, "  %s\n", problem)
		}
	}

	fmt.Fprintf(stdout, "Passed %d CLI cases.\n", passed)
	if failed > 0 {
		fmt.Fprintf(stderr, "FAILED %d CLI cases.\n", failed)
		fmt.Fprintln(stderr, "FINAL ACCEPTANCE: FAIL")
		return 1
	}
	fmt.Fprintln(stdout, "FINAL ACCEPTANCE: PASS")
	return 0
}

// parseManifest decodes the manifest, tolerating a UTF-8 BOM and rejecting
// unknown fields so a misspelt override cannot be silently ignored.
func parseManifest(data []byte) (*manifest, error) {
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m manifest
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

// placeholders returns the substitution pairs for one run directory.
// {guide_ref} is the Git ref of the guide URL in the help text: the release
// tag, or master for a dev build.
func placeholders(runDir, sep, version string) []string {
	guideRef := version
	if guideRef == "dev" {
		guideRef = "master"
	}
	return []string{"{run_dir}", runDir, "{p}", sep, "{version}", version, "{guide_ref}", guideRef}
}

func substitute(s string, subs []string) string {
	for i := 0; i+1 < len(subs); i += 2 {
		s = strings.ReplaceAll(s, subs[i], subs[i+1])
	}
	return s
}

// expectedFor resolves a case's expected outcome on goos: the base
// expectation, the host's override on top, then placeholder substitution.
func expectedFor(c acceptCase, goos string, subs []string) outcome {
	want := c.Expect
	ov := c.ExpectLinux
	if goos == "windows" {
		ov = c.ExpectWindows
	}
	if ov != nil {
		if ov.Exit != nil {
			want.Exit = *ov.Exit
		}
		if ov.Stdout != nil {
			want.Stdout = *ov.Stdout
		}
		if ov.Stderr != nil {
			want.Stderr = *ov.Stderr
		}
	}
	want.Stdout = substitute(want.Stdout, subs)
	want.Stderr = substitute(want.Stderr, subs)
	return want
}

func compare(want, got outcome) []string {
	var problems []string
	if want.Exit != got.Exit {
		problems = append(problems, fmt.Sprintf("exit: expected %d, actual %d", want.Exit, got.Exit))
	}
	for _, s := range []struct{ name, want, got string }{
		{"stdout", want.Stdout, got.Stdout},
		{"stderr", want.Stderr, got.Stderr},
	} {
		if s.want != s.got {
			problems = append(problems,
				fmt.Sprintf("%s: expected %q", s.name, s.want),
				fmt.Sprintf("%s: actual   %q", s.name, s.got))
		}
	}
	return problems
}

// runCase stages a fresh run directory, runs the case in it, and returns what
// the run produced and the mismatches. err reports a staging or execution
// failure.
func runCase(fixtures string, c acceptCase, version string, runTool runner) (outcome, []string, error) {
	tmp, err := os.MkdirTemp("", "pcm-accept-")
	if err != nil {
		return outcome{}, nil, err
	}
	defer os.RemoveAll(tmp)
	// Resolve symlinks (macOS /var -> /private/var) so {run_dir} is the
	// spelling the process sees as its working directory.
	if resolved, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = resolved
	}
	runDir := filepath.Join(tmp, "run")
	if err := os.Mkdir(runDir, 0o755); err != nil {
		return outcome{}, nil, err
	}
	if err := stage(fixtures, c.Stage, runDir); err != nil {
		return outcome{}, nil, err
	}

	subs := placeholders(runDir, string(filepath.Separator), version)
	args := make([]string, len(c.Args))
	for i, a := range c.Args {
		args[i] = substitute(a, subs)
	}
	want, err := readTree(runDir)
	if err != nil {
		return outcome{}, nil, err
	}
	for path, data := range c.ExpectFiles {
		want[path] = data
	}
	got, err := runTool(runDir, args, c.Stdin)
	if err != nil {
		return outcome{}, nil, err
	}
	left, err := readTree(runDir)
	if err != nil {
		return outcome{}, nil, err
	}
	problems := compare(expectedFor(c, runtime.GOOS, subs), got)
	return got, append(problems, compareFiles(want, left)...), nil
}

// readTree returns the content of every file under dir by its path with
// forward slashes.
func readTree(dir string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	return files, err
}

func compareFiles(want, got map[string]string) []string {
	var problems []string
	for _, path := range slices.Sorted(maps.Keys(want)) {
		if data, ok := got[path]; !ok {
			problems = append(problems, path+": the run removed this file")
		} else if data != want[path] {
			problems = append(problems,
				fmt.Sprintf("%s: expected %q", path, want[path]),
				fmt.Sprintf("%s: actual   %q", path, data))
		}
	}
	for _, path := range slices.Sorted(maps.Keys(got)) {
		if _, ok := want[path]; !ok {
			problems = append(problems, path+": the run left this file behind")
		}
	}
	return problems
}

// stage copies the fixture root, minus the stage-only folders, into runDir,
// then the named stage folder's files flat on top of it.
func stage(fixtures, stageName, runDir string) error {
	err := filepath.WalkDir(fixtures, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(fixtures, path)
		if err != nil || rel == "." {
			return err
		}
		if d.IsDir() {
			if _, skip := skipped[rel]; skip {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(runDir, rel), 0o755)
		}
		return copyFile(path, filepath.Join(runDir, rel))
	})
	if err != nil || stageName == "" {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(fixtures, stageName))
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			return fmt.Errorf("stage folder %s holds a subfolder %s; stage folders are copied flat", stageName, e.Name())
		}
		if err := copyFile(filepath.Join(fixtures, stageName, e.Name()), filepath.Join(runDir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

func execRunner(exe string) runner {
	return func(dir string, args []string, stdin string) (outcome, error) {
		cmd := exec.Command(exe, args...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(stdin)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		var exitErr *exec.ExitError
		switch {
		case err == nil:
		case errors.As(err, &exitErr) && exitErr.Exited():
		default:
			return outcome{}, fmt.Errorf("run %s: %v", exe, err)
		}
		return outcome{Exit: cmd.ProcessState.ExitCode(), Stdout: stdout.String(), Stderr: stderr.String()}, nil
	}
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
