package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const twoPlatforms = `[{"goos":"linux","goarch":"amd64","runner":"ubuntu-latest","exe":""},` +
	`{"goos":"windows","goarch":"arm64","runner":"windows-11-arm","exe":".exe"}]`

// writeBuild puts a program where the release workflow downloads it, without
// an executable bit, as the artifact round-trip leaves it.
func writeBuild(t *testing.T, builds, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(builds, dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(builds, dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runPack(t *testing.T, platforms, builds, out string, files ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append([]string{"--platforms", platforms, "--builds", builds, "--out", out}, files...)
	status := run(args, &stdout, &stderr)
	return status, stderr.String()
}

func TestPacksEachBuildAndListsItsChecksum(t *testing.T) {
	builds, out := t.TempDir(), filepath.Join(t.TempDir(), "release")
	writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "linux linter")
	writeBuild(t, builds, "pcm-lint-windows-arm64", "pcm-lint.exe", "windows linter")
	writeBuild(t, builds, "pcm-fmt-linux-amd64", "pcm-fmt", "linux formatter")
	writeBuild(t, builds, "pcm-fmt-windows-arm64", "pcm-fmt.exe", "windows formatter")

	if status, stderr := runPack(t, twoPlatforms, builds, out); status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}

	archives := []struct {
		name, program, content string
		open                   func(t *testing.T, archive []byte) (name string, mode os.FileMode, content string)
	}{
		{"pcm-lint-linux-amd64.tar.gz", "pcm-lint", "linux linter", openTarGz},
		{"pcm-lint-windows-arm64.zip", "pcm-lint.exe", "windows linter", openZip},
		{"pcm-fmt-linux-amd64.tar.gz", "pcm-fmt", "linux formatter", openTarGz},
		{"pcm-fmt-windows-arm64.zip", "pcm-fmt.exe", "windows formatter", openZip},
	}
	var sums strings.Builder
	for _, a := range archives {
		archive := read(t, filepath.Join(out, a.name))
		name, mode, content := a.open(t, archive)
		if name != a.program || mode.Perm() != 0o755 || content != a.content {
			t.Errorf("%s holds %q, mode %o, content %q", a.name, name, mode.Perm(), content)
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(archive), a.name)
	}
	if got := string(read(t, filepath.Join(out, "SHA256SUMS.txt"))); got != sums.String() {
		t.Errorf("SHA256SUMS.txt:\n%swant:\n%s", got, sums.String())
	}
	if files, err := os.ReadDir(out); err != nil || len(files) != len(archives)+1 {
		t.Errorf("%d files in the release, %v; want the archives and SHA256SUMS.txt", len(files), err)
	}
}

func TestAddsAFinishedFileUnchangedAndListsItsChecksum(t *testing.T) {
	builds, out := t.TempDir(), filepath.Join(t.TempDir(), "release")
	writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "linter")
	writeBuild(t, builds, "pcm-fmt-linux-amd64", "pcm-fmt", "formatter")
	writeBuild(t, builds, "notepadpp", "pcm-lang-notepadpp-1.2.3.zip", "abc")
	linux := `[{"goos":"linux","goarch":"amd64","exe":""}]`

	status, stderr := runPack(t, linux, builds, out, filepath.Join(builds, "notepadpp", "pcm-lang-notepadpp-1.2.3.zip"))
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	if got := string(read(t, filepath.Join(out, "pcm-lang-notepadpp-1.2.3.zip"))); got != "abc" {
		t.Errorf("the file in the release holds %q, want it unchanged", got)
	}
	// The published SHA-256 test vector for "abc".
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  pcm-lang-notepadpp-1.2.3.zip\n"
	sums := string(read(t, filepath.Join(out, "SHA256SUMS.txt")))
	if !strings.HasSuffix(sums, "\n"+want) || strings.Count(sums, "\n") != 3 {
		t.Errorf("SHA256SUMS.txt:\n%swant two archives, then:\n%s", sums, want)
	}
}

func TestRefusesAMissingFinishedFile(t *testing.T) {
	builds, out := t.TempDir(), filepath.Join(t.TempDir(), "release")
	writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "linter")
	writeBuild(t, builds, "pcm-fmt-linux-amd64", "pcm-fmt", "formatter")
	linux := `[{"goos":"linux","goarch":"amd64","exe":""}]`

	status, stderr := runPack(t, linux, builds, out, filepath.Join(builds, "pcm-lang-notepadpp-1.2.3.zip"))
	if status == 0 || !strings.Contains(stderr, "pcm-lang-notepadpp-1.2.3.zip") {
		t.Errorf("exit %d, stderr %q; want a failure naming the zip", status, stderr)
	}
}

// openTarGz returns the one file a .tar.gz holds, and fails on another.
func openTarGz(t *testing.T, tarball []byte) (string, os.FileMode, string) {
	t.Helper()
	unzipped, err := gzip.NewReader(bytes.NewReader(tarball))
	if err != nil {
		t.Fatal(err)
	}
	archive := tar.NewReader(unzipped)
	header, err := archive.Next()
	if err != nil {
		t.Fatal(err)
	}
	program, err := io.ReadAll(archive)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Next(); err != io.EOF {
		t.Errorf("tar.gz holds more than %s: %v", header.Name, err)
	}
	return header.Name, os.FileMode(header.Mode), string(program)
}

// openZip returns the one file a .zip holds, and fails on another.
func openZip(t *testing.T, zipped []byte) (string, os.FileMode, string) {
	t.Helper()
	files, err := zip.NewReader(bytes.NewReader(zipped), int64(len(zipped)))
	if err != nil {
		t.Fatal(err)
	}
	if len(files.File) != 1 {
		t.Fatalf("zip holds %d files, want one", len(files.File))
	}
	entry, err := files.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	program, err := io.ReadAll(entry)
	if err != nil {
		t.Fatal(err)
	}
	return files.File[0].Name, files.File[0].Mode(), string(program)
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestRefuses(t *testing.T) {
	cases := []struct {
		name, platforms string
		prepare         func(t *testing.T, builds, out string)
		want            string
	}{
		{"a missing build", twoPlatforms, func(t *testing.T, builds, out string) {
			writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "program")
		}, "pcm-lint-windows-arm64"},
		{"a missing build of the formatter", twoPlatforms, func(t *testing.T, builds, out string) {
			writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "program")
			writeBuild(t, builds, "pcm-lint-windows-arm64", "pcm-lint.exe", "program")
			writeBuild(t, builds, "pcm-fmt-windows-arm64", "pcm-fmt.exe", "program")
		}, "pcm-fmt-linux-amd64"},
		{"no platforms", "[]", func(*testing.T, string, string) {}, "no platforms"},
		{"a list that is not JSON", "linux", func(*testing.T, string, string) {}, "--platforms"},
		{"an output directory that exists", twoPlatforms, func(t *testing.T, builds, out string) {
			if err := os.MkdirAll(out, 0o755); err != nil {
				t.Fatal(err)
			}
		}, "release"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			builds, out := t.TempDir(), filepath.Join(t.TempDir(), "release")
			c.prepare(t, builds, out)
			status, stderr := runPack(t, c.platforms, builds, out)
			if status == 0 || !strings.Contains(stderr, c.want) {
				t.Errorf("exit %d, stderr %q; want a failure naming %q", status, stderr, c.want)
			}
		})
	}
}
