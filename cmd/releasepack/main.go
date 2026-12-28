// Command releasepack packages the pcm-lint and pcm-fmt programs of a
// release.
//
// Usage:
//
//	releasepack --platforms "$(tools/release/platforms.sh all)" --builds DIR --out DIR [FILE...]
//
// For each tool and platform it takes the program from
// BUILDS/TOOL-GOOS-GOARCH/ and writes OUT/TOOL-GOOS-GOARCH.zip for Windows or
// .tar.gz for the other systems. Each archive holds the program
// alone, marked executable: GitHub's workflow artifacts drop file modes.
// Each FILE is a finished download, such as the zip of cmd/notepadpack, the
// wheel of the Pygments lexer or the .vsix of the VS Code extension, and is
// copied to OUT as it is.
// OUT/SHA256SUMS.txt lists every archive, then every FILE, in the form
// `sha256sum -c` reads. A missing program or FILE, or an OUT that already
// exists, is a failure.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// tools are the programs of a release, in the order SHA256SUMS.txt lists them.
var tools = []string{"pcm-lint", "pcm-fmt"}

// platform is one entry of the list tools/release/platforms.sh prints. Exe is
// the file name suffix of a program there.
type platform struct {
	Goos, Goarch, Exe string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("releasepack", flag.ContinueOnError)
	flags.SetOutput(stderr)
	list := flags.String("platforms", "", "platforms to package, as JSON")
	builds := flags.String("builds", "", "directory holding one directory per build")
	out := flags.String("out", "", "directory to create for the archives")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *list == "" || *builds == "" || *out == "" {
		fmt.Fprintln(stderr, "releasepack: --platforms, --builds and --out are required")
		return 2
	}
	if err := packAll(*list, *builds, *out, flags.Args(), stdout); err != nil {
		fmt.Fprintf(stderr, "releasepack: %v\n", err)
		return 1
	}
	return 0
}

func packAll(list, builds, out string, files []string, stdout io.Writer) error {
	var platforms []platform
	if err := json.Unmarshal([]byte(list), &platforms); err != nil {
		return fmt.Errorf("--platforms: %w", err)
	}
	if len(platforms) == 0 {
		return errors.New("no platforms to package")
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		return err
	}
	var sums bytes.Buffer
	add := func(name string, content []byte) error {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(content), name)
		return os.WriteFile(filepath.Join(out, name), content, 0o644)
	}
	for _, tool := range tools {
		for _, p := range platforms {
			name, archive, err := pack(tool, p, builds)
			if err != nil {
				return err
			}
			if err := add(name, archive); err != nil {
				return err
			}
		}
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if err := add(filepath.Base(file), content); err != nil {
			return err
		}
	}
	fmt.Fprint(stdout, sums.String())
	return os.WriteFile(filepath.Join(out, "SHA256SUMS.txt"), sums.Bytes(), 0o644)
}

// pack returns the archive of one tool for one platform, and its file name.
func pack(tool string, p platform, builds string) (string, []byte, error) {
	build := fmt.Sprintf("%s-%s-%s", tool, p.Goos, p.Goarch)
	name, write := build+".tar.gz", tarGz
	if p.Goos == "windows" {
		name, write = build+".zip", zipped
	}
	path := filepath.Join(builds, build, tool+p.Exe)
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, err
	}
	program, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	archive, err := write(tool+p.Exe, program, info.ModTime())
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", name, err)
	}
	return name, archive, nil
}

func tarGz(name string, program []byte, modified time.Time) ([]byte, error) {
	var archive bytes.Buffer
	compressed := gzip.NewWriter(&archive)
	files := tar.NewWriter(compressed)
	header := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(program)), ModTime: modified}
	if err := files.WriteHeader(header); err != nil {
		return nil, err
	}
	if _, err := files.Write(program); err != nil {
		return nil, err
	}
	if err := errors.Join(files.Close(), compressed.Close()); err != nil {
		return nil, err
	}
	return archive.Bytes(), nil
}

func zipped(name string, program []byte, modified time.Time) ([]byte, error) {
	var archive bytes.Buffer
	files := zip.NewWriter(&archive)
	header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified}
	header.SetMode(0o755)
	file, err := files.CreateHeader(header)
	if err != nil {
		return nil, err
	}
	if _, err := file.Write(program); err != nil {
		return nil, err
	}
	if err := files.Close(); err != nil {
		return nil, err
	}
	return archive.Bytes(), nil
}
