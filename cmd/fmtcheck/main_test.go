package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const header = fixtureHeader + "\r\n"

// tools fakes the two executables with functions from input to output.
func tools(format, lint func(string) string) toolset {
	return toolset{
		format: func(script []byte) ([]byte, error) { return []byte(format(string(script))), nil },
		lint:   func(script []byte) (string, error) { return lint(string(script)), nil },
	}
}

func trim(s string) string { return strings.ReplaceAll(s, " \r\n", "\r\n") }

func silent(string) string { return "" }

func TestCheckScript(t *testing.T) {
	finding := func(line, check string) string {
		return "script:" + line + ": warning: Some text. [" + check + "]\n"
	}
	for name, tc := range map[string]struct {
		format, lint func(string) string
		problems     []string
	}{
		"stable and silent": {trim, silent, nil},
		"output that changes again": {func(s string) string { return s + " " }, silent,
			[]string{"formatting the output again changes it"}},
		"a finding that goes away": {trim, func(s string) string {
			if strings.Contains(s, " \r\n") {
				return finding("1", "a")
			}
			return ""
		}, []string{"pcm-lint no longer reports: 1: warning [a]"}},
		"a finding that moves": {trim, func(s string) string {
			if strings.Contains(s, " \r\n") {
				return finding("1", "a")
			}
			return finding("2", "a")
		}, []string{"pcm-lint no longer reports: 1: warning [a]", "pcm-lint newly reports: 2: warning [a]"}},
		"a note is no finding": {trim, func(s string) string {
			return "script: note: Read " + s[:len(s)-2] + ".\n"
		}, nil},
		"another wording is no change": {trim, func(s string) string {
			return "script:1: error: The value " + s[:len(s)-2] + " is wrong. [a]\n"
		}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := checkScript([]byte("x = 1 \r\n"), tools(tc.format, tc.lint)); !reflect.DeepEqual(got, tc.problems) {
				t.Errorf("problems = %q, want %q", got, tc.problems)
			}
		})
	}
}

func TestAnUnreadableFindingIsAProblem(t *testing.T) {
	got := checkScript([]byte("x"), tools(trim, func(string) string { return "script: what\n" }))
	if want := []string{`unrecognized pcm-lint output "script: what"`}; !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}

func TestCheckPair(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("good.after.pcm", header+"x = 1\r\n")
	write("wrong.after.pcm", header+"x = 2\r\n")
	write("bare.after.pcm", "x = 1\r\n")
	for before, want := range map[string][]string{
		write("good.before.pcm", header+"x = 1 \r\n"):  nil,
		write("wrong.before.pcm", header+"x = 1 \r\n"): {`output: line 2: expected "x = 2\r\n", actual "x = 1\r\n"`},
		write("alone.before.pcm", header+"x = 1 \r\n"): {"no alone.after.pcm beside it"},
		write("bare.before.pcm", "x = 1 \r\n"):         {"line 1: missing header " + `"` + fixtureHeader + `"`},
	} {
		if got := checkPair(before, tools(trim, silent)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: problems = %q, want %q", filepath.Base(before), got, want)
		}
	}
}

func TestCollect(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.pcm", "b.para", "c.txt", "d.before.pcm", "d.after.pcm"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	befores, err := collect([]string{dir}, isBefore)
	if err != nil || !reflect.DeepEqual(befores, []string{filepath.Join(dir, "d.before.pcm")}) {
		t.Errorf("befores = %q, %v", befores, err)
	}
	if _, err := collect([]string{t.TempDir()}, isScript); err == nil {
		t.Error("an empty directory must fail, not pass silently")
	}
}
