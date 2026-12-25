// Command notepadpack builds the zip that a Notepad++ user downloads.
//
// Usage:
//
//	notepadpack [--root DIR] --tag vX.Y.Z --out DIR
//
// It writes DIR/pcm-lang-notepadpp-X.Y.Z.zip from every file under
// editors/notepadpp/, the licence, and the shared highlighting samples, renamed
// to .para so that Notepad++ colours them. The version goes into the install
// notes. A file that is missing or not expected is a failure, and so is a
// completion file without a language of the same name, or a sample without an
// item in the manual checklist. To ship another file, put
// it in editors/notepadpp/ and add it to shipped.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	highlight "pcm-lang/tools/highlight"
)

const (
	notes       = "INSTALL.txt"
	checklist   = "CHECKLIST.txt"
	licence     = "LICENSE.txt"
	completions = "autoCompletion/"
	samplesDir  = "samples/"
)

// shipped lists what the zip must hold, the samples apart.
var shipped = []string{
	notes,
	checklist,
	licence,
	"pcm-lang-light.xml",
	"pcm-lang-dark.xml",
	completions + "pcm-lang-light.xml",
	completions + "pcm-lang-dark.xml",
}

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("notepadpack", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "the repository")
	tag := flags.String("tag", "", "release tag the zip is built for")
	out := flags.String("out", "", "folder to write the zip to")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *tag == "" || *out == "" || flags.NArg() > 0 {
		fmt.Fprintln(stderr, "notepadpack: --tag and --out are required, and nothing else but --root")
		return 2
	}
	if err := pack(*root, *tag, *out, stdout); err != nil {
		fmt.Fprintf(stderr, "notepadpack: %v\n", err)
		return 1
	}
	return 0
}

func pack(root, tag, out string, stdout io.Writer) error {
	if !releaseTag.MatchString(tag) {
		return fmt.Errorf("%q is not a release tag; use vX.Y.Z", tag)
	}
	version := strings.TrimPrefix(tag, "v")
	target := filepath.Join(out, "pcm-lang-notepadpp-"+version+".zip")
	// A failure must not leave an older zip that looks like the new one.
	if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	files, err := collect(root)
	if err != nil {
		return err
	}
	if err := check(files); err != nil {
		return err
	}
	if err := stamp(files, version); err != nil {
		return err
	}
	for name, content := range files {
		if strings.HasSuffix(name, ".txt") {
			files[name] = crlf(content)
		}
	}
	archive, err := zipped(files)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, archive, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "notepadpack: %s holds %d files\n", target, len(files))
	return nil
}

// collect returns the content of each file of the zip, by its name there.
func collect(root string) (map[string][]byte, error) {
	files := map[string][]byte{}
	surface := os.DirFS(filepath.Join(root, "editors", "notepadpp"))
	err := fs.WalkDir(surface, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[name], err = fs.ReadFile(surface, name)
		return err
	})
	if err != nil {
		return nil, err
	}
	if files[licence], err = os.ReadFile(filepath.Join(root, "LICENSE")); err != nil {
		return nil, err
	}

	// ReadSamples refuses a sample without CR LF line ends.
	folder := os.DirFS(filepath.Join(root, "tools", "highlight", "samples"))
	samples, err := highlight.ReadSamples(folder)
	if err != nil {
		return nil, fmt.Errorf("samples: %w", err)
	}
	for _, sample := range samples {
		if files[samplesDir+sample.Name+".para"], err = fs.ReadFile(folder, sample.Name+".pcm"); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// check returns every fault in what the zip would hold.
func check(files map[string][]byte) error {
	var faults []error
	for _, name := range shipped {
		if files[name] == nil {
			faults = append(faults, fmt.Errorf("missing: %s", name))
		}
	}
	languages := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !slices.Contains(shipped, name) && !strings.HasPrefix(name, samplesDir) {
			faults = append(faults, fmt.Errorf("unexpected: %s", name))
		}
		if path.Dir(name) == "." && path.Ext(name) == ".xml" {
			var file struct {
				UserLang []struct {
					Name string `xml:"name,attr"`
				}
			}
			if err := xml.Unmarshal(files[name], &file); err != nil {
				faults = append(faults, fmt.Errorf("%s: %w", name, err))
			}
			for _, language := range file.UserLang {
				languages[language.Name] = true
			}
		}
	}
	// Notepad++ finds a completion file by the name of the language.
	for _, name := range slices.Sorted(maps.Keys(files)) {
		base, inFolder := strings.CutPrefix(name, completions)
		if language := strings.TrimSuffix(base, ".xml"); inFolder && !languages[language] {
			faults = append(faults, fmt.Errorf("%s: no language is named %s", name, language))
		}
	}
	// Nothing else tests the colours and folds of a sample in Notepad++.
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if sample, inFolder := strings.CutPrefix(name, samplesDir); inFolder && files[checklist] != nil && !hasItem(files[checklist], sample) {
			faults = append(faults, fmt.Errorf("%s: no item for %s with a light and a dark result", checklist, sample))
		}
	}
	return errors.Join(faults...)
}

// hasItem reports whether the checklist has a numbered item for a sample, with
// room for the result in light mode and in dark mode.
func hasItem(list []byte, sample string) bool {
	item := regexp.MustCompile(`(?m)^[0-9]+\. samples\\` + regexp.QuoteMeta(sample) + `\r?\n +Light: \[ \] pass \[ \] fail +Dark: \[ \] pass \[ \] fail\r?$`)
	return item.Match(list)
}

// stamp writes the version into the install notes, over their placeholder.
func stamp(files map[string][]byte, version string) error {
	const line = "\nVersion %s"
	placeholder := []byte(fmt.Sprintf(line, "0.0.0"))
	if found := bytes.Count(files[notes], placeholder); found != 1 {
		return fmt.Errorf("%s holds the line \"Version 0.0.0\" %d times, want once", notes, found)
	}
	files[notes] = bytes.Replace(files[notes], placeholder, []byte(fmt.Sprintf(line, version)), 1)
	return nil
}

// crlf returns text with CR LF line ends, whichever the checkout gave it: an
// old Windows Notepad shows a file with bare line feeds as one line.
func crlf(text []byte) []byte {
	text = bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))
}

func zipped(files map[string][]byte) ([]byte, error) {
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	built := time.Now()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: built})
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return archive.Bytes(), nil
}
