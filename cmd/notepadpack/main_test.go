package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const repository = "../.."

// packed runs the command and returns its exit status, what it printed as
// errors, and the zip's path.
func packed(t *testing.T, root, tag string) (status int, stderr, path string) {
	t.Helper()
	out := t.TempDir()
	var stdout, errors bytes.Buffer
	status = run([]string{"--root", root, "--tag", tag, "--out", out}, &stdout, &errors)
	return status, errors.String(), filepath.Join(out, "pcm-lang-notepadpp-"+strings.TrimPrefix(tag, "v")+".zip")
}

// unpack returns the content of each file of a zip.
func unpack(t *testing.T, path string) map[string]string {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	files := map[string]string{}
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[file.Name] = string(content)
	}
	return files
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestPacksTheRepository(t *testing.T) {
	status, stderr, path := packed(t, repository, "v1.2.3")
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	files := unpack(t, path)

	for _, name := range []string{
		"INSTALL.txt",
		"CHECKLIST.txt",
		"LICENSE.txt",
		"pcm-lang-light.xml",
		"pcm-lang-dark.xml",
		"autoCompletion/pcm-lang-light.xml",
		"autoCompletion/pcm-lang-dark.xml",
	} {
		if files[name] == "" {
			t.Errorf("%s is missing or empty", name)
		}
	}

	samples, err := filepath.Glob(repository + "/tools/highlight/samples/*.pcm")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples: %v", err)
	}
	for _, sample := range samples {
		name := "samples/" + strings.TrimSuffix(filepath.Base(sample), ".pcm") + ".para"
		if files[name] != read(t, sample) {
			t.Errorf("%s is not the sample %s, byte for byte", name, sample)
		}
	}
	for name := range files {
		if strings.HasSuffix(name, ".tokens") || strings.HasSuffix(name, ".pcm") {
			t.Errorf("%s does not belong in the zip", name)
		}
	}
}

// Windows programs of any age show these files, so they have CR LF line ends.
func TestStampsTheVersionIntoTheInstallNotes(t *testing.T) {
	source := repository + "/editors/notepadpp/INSTALL.txt"
	before := read(t, source)
	for tag, want := range map[string]string{
		"v1.2.3": "\r\nVersion 1.2.3\r\n",
		"v0.0.0": "\r\nVersion 0.0.0\r\n", // the placeholder
	} {
		status, stderr, path := packed(t, repository, tag)
		if status != 0 {
			t.Fatalf("%s: exit %d: %s", tag, status, stderr)
		}
		files := unpack(t, path)
		if !strings.Contains(files["INSTALL.txt"], want) {
			t.Errorf("%s: the install notes do not hold the line %q", tag, want)
		}
		for _, name := range []string{"INSTALL.txt", "CHECKLIST.txt", "LICENSE.txt"} {
			if strings.Count(files[name], "\n") != strings.Count(files[name], "\r\n") {
				t.Errorf("%s: a line does not end in CR LF", name)
			}
		}
	}
	if read(t, source) != before {
		t.Error("the committed install notes changed")
	}
}

// Each case spoils a copy of the repository's files. The command must name the
// fault and leave no zip, not even an older one of the same name.
func TestRefuses(t *testing.T) {
	const surface, samples = "editors/notepadpp/", "tools/highlight/samples/"
	remove := func(name string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	write := func(name, content string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	replace := func(name, old, new string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			content := read(t, filepath.Join(root, name))
			if !strings.Contains(content, old) {
				t.Fatalf("%s does not hold %q", name, old)
			}
			write(name, strings.ReplaceAll(content, old, new))(t, root)
		}
	}
	cases := []struct {
		name, tag string
		spoil     func(t *testing.T, root string)
		want      string
	}{
		{"a missing language file", "v1.2.3", remove(surface + "pcm-lang-dark.xml"), "missing: pcm-lang-dark.xml"},
		{"a missing completion file", "v1.2.3", remove(surface + "autoCompletion/pcm-lang-light.xml"), "missing: autoCompletion/pcm-lang-light.xml"},
		{"missing install notes", "v1.2.3", remove(surface + "INSTALL.txt"), "INSTALL.txt"},
		{"a missing checklist", "v1.2.3", remove(surface + "CHECKLIST.txt"), "missing: CHECKLIST.txt"},
		{"a sample without an item in the checklist", "v1.2.3",
			replace(surface+"CHECKLIST.txt", `. samples\loops.para`, `. the loops, see samples\loops.para`), "CHECKLIST.txt: no item for loops.para"},
		{"a missing licence", "v1.2.3", remove("LICENSE"), "LICENSE"},
		{"a missing sample", "v1.2.3", remove(samples + "loops.pcm"), "loops.pcm"},
		{"an unexpected file", "v1.2.3", write(surface+"backup.xml", "x"), "unexpected: backup.xml"},
		{"a completion file without a language of its name", "v1.2.3",
			replace(surface+"pcm-lang-dark.xml", `name="pcm-lang-dark"`, `name="pcm-dark"`), "autoCompletion/pcm-lang-dark.xml: no language is named pcm-lang-dark"},
		{"a sample with bare line feeds", "v1.2.3", replace(samples+"loops.pcm", "\r\n", "\n"), "loops.pcm"},
		{"install notes without the placeholder", "v1.2.3", replace(surface+"INSTALL.txt", "Version 0.0.0", "Version 1.0.0"), "Version 0.0.0"},
		{"a tag that is no release tag", "v1.2", func(*testing.T, string) {}, "vX.Y.Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, out := t.TempDir(), t.TempDir()
			for _, folder := range []string{surface, samples} {
				if err := os.CopyFS(filepath.Join(root, folder), os.DirFS(filepath.Join(repository, folder))); err != nil {
					t.Fatal(err)
				}
			}
			write("LICENSE", read(t, repository+"/LICENSE"))(t, root)
			c.spoil(t, root)
			older := filepath.Join(out, "pcm-lang-notepadpp-1.2.3.zip")
			if err := os.WriteFile(older, []byte("older"), 0o644); err != nil {
				t.Fatal(err)
			}

			var stdout, stderr bytes.Buffer
			status := run([]string{"--root", root, "--tag", c.tag, "--out", out}, &stdout, &stderr)
			if status == 0 || !strings.Contains(stderr.String(), c.want) {
				t.Errorf("exit %d, stderr %q; want a failure naming %q", status, stderr.String(), c.want)
			}
			if _, err := os.Stat(older); c.tag == "v1.2.3" && err == nil {
				t.Error("a zip of that version is still there")
			}
		})
	}
}
