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

func pack(t *testing.T, platforms, builds, out string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	status := run([]string{"--platforms", platforms, "--builds", builds, "--out", out}, &stdout, &stderr)
	return status, stderr.String()
}

func TestPacksEachBuildAndListsItsChecksum(t *testing.T) {
	builds, out := t.TempDir(), filepath.Join(t.TempDir(), "release")
	writeBuild(t, builds, "pcm-lint-linux-amd64", "pcm-lint", "linux program")
	writeBuild(t, builds, "pcm-lint-windows-arm64", "pcm-lint.exe", "windows program")

	if status, stderr := pack(t, twoPlatforms, builds, out); status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}

	tarball := read(t, filepath.Join(out, "pcm-lint-linux-amd64.tar.gz"))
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
	if header.Name != "pcm-lint" || header.Mode != 0o755 || string(program) != "linux program" {
		t.Errorf("tar.gz holds %q, mode %o, content %q", header.Name, header.Mode, program)
	}
	if _, err := archive.Next(); err != io.EOF {
		t.Errorf("tar.gz holds more than the program: %v", err)
	}

	zipped := read(t, filepath.Join(out, "pcm-lint-windows-arm64.zip"))
	files, err := zip.NewReader(bytes.NewReader(zipped), int64(len(zipped)))
	if err != nil {
		t.Fatal(err)
	}
	if len(files.File) != 1 || files.File[0].Name != "pcm-lint.exe" {
		t.Fatalf("zip holds %d files, want only pcm-lint.exe", len(files.File))
	}
	entry, err := files.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	if program, err := io.ReadAll(entry); err != nil || string(program) != "windows program" {
		t.Errorf("pcm-lint.exe holds %q, %v", program, err)
	}

	want := fmt.Sprintf("%x  pcm-lint-linux-amd64.tar.gz\n%x  pcm-lint-windows-arm64.zip\n",
		sha256.Sum256(tarball), sha256.Sum256(zipped))
	if got := string(read(t, filepath.Join(out, "SHA256SUMS.txt"))); got != want {
		t.Errorf("SHA256SUMS.txt:\n%swant:\n%s", got, want)
	}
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
			status, stderr := pack(t, c.platforms, builds, out)
			if status == 0 || !strings.Contains(stderr, c.want) {
				t.Errorf("exit %d, stderr %q; want a failure naming %q", status, stderr, c.want)
			}
		})
	}
}
