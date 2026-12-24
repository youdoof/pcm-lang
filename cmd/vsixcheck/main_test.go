package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const sourceManifest = `{
  "name": "pcm-lang",
  "version": "0.0.0",
  "main": "./out/src/extension.js",
  "icon": "images/icon.png",
  "contributes": {
    "languages": [{"id": "pcm", "configuration": "./language-configuration.json"}],
    "grammars": [{"path": "./syntaxes/pcm.tmLanguage.json"}],
    "snippets": [{"path": "./snippets/pcm.json"}]
  }
}`

// target is a platform of the fixture package.
type target struct{ goos, goarch, exe string }

func (p target) path() string {
	return fmt.Sprintf("extension/bin/%s-%s/pcm-lint%s", p.goos, p.goarch, p.exe)
}

func (p target) json() string {
	return fmt.Sprintf(`{"goos":%q,"goarch":%q,"runner":"any","exe":%q}`, p.goos, p.goarch, p.exe)
}

// targets returns the platform the test runs on and one of the other system,
// so there is always a Linux program and a Windows program.
func targets() (host, other target) {
	linux, windows := target{"linux", runtime.GOARCH, ""}, target{"windows", runtime.GOARCH, ".exe"}
	if runtime.GOOS == "windows" {
		return windows, linux
	}
	return linux, windows
}

// build compiles pcm-lint for a platform, stamped with a version.
func build(t *testing.T, p target, version string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "program")
	cmd := exec.Command("go", "build", "-ldflags", "-s -w -X main.version="+version, "-o", out, "../pcm-lint")
	cmd.Env = append(os.Environ(), "GOOS="+p.goos, "GOARCH="+p.goarch, "CGO_ENABLED=0")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	program, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(program)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// source writes the extension's folder, files that must not ship included.
func source(t *testing.T, readme bool) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "package.json"), sourceManifest)
	for _, name := range []string{"extension.ts", "vocabulary.ts", "vocabulary.json"} {
		write(t, filepath.Join(dir, "src", name), "")
	}
	write(t, filepath.Join(dir, "test", "grammar.test.ts"), "")
	write(t, filepath.Join(dir, "images", "icon.svg"), "")
	if readme {
		write(t, filepath.Join(dir, "README.md"), "# PCM")
	}
	return dir
}

type entry struct {
	content string
	mode    os.FileMode
}

func checkFiles(t *testing.T, dir string, files map[string]entry) (status int, stdout, stderr string) {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, file := range files {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(file.mode)
		w, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(file.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	vsix := filepath.Join(t.TempDir(), "pcm.vsix")
	write(t, vsix, archive.String())
	host, other := targets()
	var out, errs bytes.Buffer
	status = run([]string{"--platforms", "[" + host.json() + "," + other.json() + "]",
		"--extension", dir, "--tag", "v1.2.3", vsix}, &out, &errs)
	return status, out.String(), errs.String()
}

func TestPackage(t *testing.T) {
	host, other := targets()
	hostProgram, otherProgram := build(t, host, "v1.2.3"), build(t, other, "v1.2.3")
	stale := build(t, host, "v1.2.2")
	linux := host.path()
	if other.goos == "linux" {
		linux = other.path()
	}

	// complete is a sound package. Each case below changes one thing in it.
	complete := func() map[string]entry {
		files := map[string]entry{
			"extension/package.json": {strings.Replace(sourceManifest, "0.0.0", "1.2.3", 1), 0o644},
			host.path():              {hostProgram, 0o755},
			other.path():             {otherProgram, 0o755},
		}
		for _, name := range []string{
			"[Content_Types].xml",
			"extension.vsixmanifest",
			"extension/LICENSE.txt",
			"extension/images/icon.png",
			"extension/language-configuration.json",
			"extension/syntaxes/pcm.tmLanguage.json",
			"extension/snippets/pcm.json",
			"extension/out/src/extension.js",
			"extension/out/src/vocabulary.js",
			"extension/out/src/vocabulary.json",
		} {
			files[name] = entry{"", 0o644}
		}
		return files
	}
	without := func(name string) func(map[string]entry) {
		return func(files map[string]entry) { delete(files, name) }
	}
	with := func(name, content string, mode os.FileMode) func(map[string]entry) {
		return func(files map[string]entry) { files[name] = entry{content, mode} }
	}
	cases := []struct {
		name   string
		readme bool
		change func(map[string]entry)
		want   string // the one fault reported; "" for a sound package
	}{
		{"complete", false, func(map[string]entry) {}, ""},
		{"with a README", true, with("extension/readme.md", "# PCM", 0o644), ""},
		{"README left out", true, func(map[string]entry) {}, "missing: extension/readme.md"},
		{"program missing", false, without(other.path()), "missing: " + other.path()},
		{"licence missing", false, without("extension/LICENSE.txt"), "missing: extension/LICENSE.txt"},
		{"snippets missing", false, without("extension/snippets/pcm.json"), "missing: extension/snippets/pcm.json"},
		{"module missing", false, without("extension/out/src/vocabulary.js"), "missing: extension/out/src/vocabulary.js"},
		{"a test included", false, with("extension/out/test/grammar.test.js", "", 0o644), "unexpected: extension/out/test/grammar.test.js"},
		{"icon source included", false, with("extension/images/icon.svg", "", 0o644), "unexpected: extension/images/icon.svg"},
		{"not executable", false, func(files map[string]entry) { files[linux] = entry{files[linux].content, 0o644} },
			linux + ": not executable"},
		{"program of another system", false, with(other.path(), hostProgram, 0o755),
			fmt.Sprintf("%s: built for %s/%s", other.path(), host.goos, host.goarch)},
		{"not a program", false, with(other.path(), "text", 0o755), other.path() + ": not a Go program"},
		{"another stamp", false, with(host.path(), stale, 0o755),
			host.path() + `: --version prints "pcm-lint v1.2.2", want "pcm-lint v1.2.3"`},
		{"placeholder version", false, with("extension/package.json", sourceManifest, 0o644),
			`extension/package.json: version "0.0.0", want "1.2.3"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := complete()
			c.change(files)
			status, stdout, stderr := checkFiles(t, source(t, c.readme), files)
			if c.want == "" {
				if status != 0 || stderr != "" || !strings.Contains(stdout, fmt.Sprintf("%d files", len(files))) {
					t.Errorf("exit %d, stdout %q, stderr %q", status, stdout, stderr)
				}
				return
			}
			if want := "vsixcheck: " + c.want + "\n"; status != 1 || stderr != want {
				t.Errorf("exit %d, stderr %q; want exit 1, %q", status, stderr, want)
			}
		})
	}
}

func TestUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run(nil, &stdout, &stderr); status != 2 {
		t.Errorf("exit %d, want 2", status)
	}
}
