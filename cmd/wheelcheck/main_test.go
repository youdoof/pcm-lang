package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	info    = "pygments_pcm-1.2.3.dist-info/"
	readme  = "# PCM for Pygments\n\nInstall the wheel.\n"
	licence = "MIT License\n"

	metadata = `Metadata-Version: 2.5
Name: pygments-pcm
Version: 1.2.3
Requires-Python: >=3.9
Description-Content-Type: text/markdown
License-Expression: MIT
License-File: LICENSE
Requires-Dist: Pygments >=2.21.1

` + readme
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repository writes the files of the repository that the wheel must agree with.
func repository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "LICENSE"), licence)
	write(t, filepath.Join(root, "lexers", "pygments", "README.md"), readme)
	write(t, filepath.Join(root, "lexers", "pygments", "requirements-check.txt"),
		"# Pinned.\nflit_core==4.2.0 --hash=sha256:aa\nPygments==2.21.1 --hash=sha256:bb\n")
	return root
}

// sound returns the files of a wheel without a fault.
func sound() map[string]string {
	files := map[string]string{
		info + "METADATA":         metadata,
		info + "licenses/LICENSE": licence,
	}
	for _, name := range []string{
		"pygments_pcm/__init__.py",
		"pygments_pcm/_colours.py",
		"pygments_pcm/_words.py",
		"pygments_pcm/lexer.py",
		"pygments_pcm/styles.py",
		info + "WHEEL",
		info + "RECORD",
		info + "entry_points.txt",
	} {
		files[name] = ""
	}
	return files
}

func checkFiles(t *testing.T, name string, files map[string]string) (status int, stdout, stderr string) {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, content := range files {
		w, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	wheel := filepath.Join(t.TempDir(), name)
	write(t, wheel, archive.String())
	var out, errs bytes.Buffer
	status = run([]string{"--root", repository(t), "--tag", "v1.2.3", wheel}, &out, &errs)
	return status, out.String(), errs.String()
}

func TestWheel(t *testing.T) {
	const name = "pygments_pcm-1.2.3-py3-none-any.whl"
	without := func(name string) func(map[string]string) {
		return func(files map[string]string) { delete(files, name) }
	}
	with := func(name, content string) func(map[string]string) {
		return func(files map[string]string) { files[name] = content }
	}
	// field replaces one piece of the metadata.
	field := func(old, new string) func(map[string]string) {
		if !strings.Contains(metadata, old) {
			t.Fatalf("the metadata has no %q", old)
		}
		return with(info+"METADATA", strings.Replace(metadata, old, new, 1))
	}
	cases := []struct {
		name   string
		file   string
		change func(map[string]string)
		want   string // the one fault reported; "" for a sound wheel
	}{
		{"sound", name, func(map[string]string) {}, ""},
		{"module missing", name, without("pygments_pcm/styles.py"), "missing: pygments_pcm/styles.py"},
		{"licence missing", name, without(info + "licenses/LICENSE"), "missing: " + info + "licenses/LICENSE"},
		{"metadata missing", name, without(info + "METADATA"), "missing: " + info + "METADATA"},
		{"a test included", name, with("tests/test_lexer.py", ""), "unexpected: tests/test_lexer.py"},
		{"a new module", name, with("pygments_pcm/extra.py", ""), "unexpected: pygments_pcm/extra.py"},
		{"file name of another version", "pygments_pcm-1.2.2-py3-none-any.whl", func(map[string]string) {},
			`the file is named pygments_pcm-1.2.2-py3-none-any.whl, want ` + name},
		{"placeholder version", name, field("Version: 1.2.3", "Version: 0.0.0"), `METADATA: Version is "0.0.0", want "1.2.3"`},
		{"another package", name, field("Name: pygments-pcm", "Name: pcm"), `METADATA: Name is "pcm", want "pygments-pcm"`},
		{"another licence", name, field("License-Expression: MIT", "License-Expression: BSD-2-Clause"),
			`METADATA: License-Expression is "BSD-2-Clause", want "MIT"`},
		{"no licence named", name, field("License-Expression: MIT\n", ""), `METADATA: License-Expression is "", want "MIT"`},
		{"another Python", name, field(">=3.9", ">=3.10"), `METADATA: Requires-Python is ">=3.10", want ">=3.9"`},
		{"a Pygments version that no check ran", name, field(">=2.21.1", ">=2.20"),
			`METADATA: Requires-Dist is "Pygments >=2.20", want "Pygments >=2.21.1"`},
		{"a second dependency", name, field("Requires-Dist: Pygments >=2.21.1\n", "Requires-Dist: Pygments >=2.21.1\nRequires-Dist: rich\n"),
			`METADATA: Requires-Dist is "Pygments >=2.21.1, rich", want "Pygments >=2.21.1"`},
		{"another README", name, field(readme, "# Old\n"), "METADATA: the description is not lexers/pygments/README.md"},
		{"no README", name, field("\n\n"+readme, "\n"), "METADATA: the description is not lexers/pygments/README.md"},
		{"another licence text", name, with(info+"licenses/LICENSE", "All rights reserved\n"),
			info + "licenses/LICENSE is not the repository's LICENSE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := sound()
			c.change(files)
			status, stdout, stderr := checkFiles(t, c.file, files)
			if c.want == "" {
				if status != 0 || stderr != "" || !strings.Contains(stdout, fmt.Sprintf("%d files", len(files))) {
					t.Errorf("exit %d, stdout %q, stderr %q", status, stdout, stderr)
				}
				return
			}
			if want := "wheelcheck: " + c.want + "\n"; status != 1 || stderr != want {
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
