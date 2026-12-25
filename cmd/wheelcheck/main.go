// Command wheelcheck checks what the wheel of the Pygments lexer holds.
//
// Usage:
//
//	wheelcheck [--root DIR] --tag vX.Y.Z FILE.whl
//
// The wheel must hold exactly the files in modules and the package's own
// records, the licence among them. Its name and its metadata must carry the
// tag's version. The metadata must also name the licence, the oldest Python,
// and as the oldest Pygments the version pinned in
// lexers/pygments/requirements-check.txt, the one the checks run against. To
// ship another module, add it to modules. tools/release/pygments-wheel.sh
// installs the wheel and runs it.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// modules lists the code the wheel must hold.
var modules = []string{
	"pygments_pcm/__init__.py",
	"pygments_pcm/_colours.py",
	"pygments_pcm/_words.py",
	"pygments_pcm/lexer.py",
	"pygments_pcm/styles.py",
}

var pinnedPygments = regexp.MustCompile(`(?m)^Pygments==(\S+)`)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("wheelcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "the repository")
	tag := flags.String("tag", "", "release tag the wheel is built for")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *tag == "" || flags.NArg() != 1 {
		fmt.Fprintln(stderr, "wheelcheck: --tag and one .whl file are required")
		return 2
	}
	faults, err := check(*root, strings.TrimPrefix(*tag, "v"), flags.Arg(0), stdout)
	if err != nil {
		faults = append(faults, err.Error())
	}
	for _, fault := range faults {
		fmt.Fprintf(stderr, "wheelcheck: %s\n", fault)
	}
	if len(faults) > 0 {
		return 1
	}
	return 0
}

// check returns what is wrong with the wheel, or an error if it cannot tell.
// It describes a sound wheel on stdout.
func check(root, version, wheel string, stdout io.Writer) ([]string, error) {
	archive, err := zip.OpenReader(wheel)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	var faults []string
	base := filepath.Base(wheel)
	if want := "pygments_pcm-" + version + "-py3-none-any.whl"; base != want {
		faults = append(faults, fmt.Sprintf("the file is named %s, want %s", base, want))
	}

	info := "pygments_pcm-" + version + ".dist-info/"
	metadata, licence := info+"METADATA", info+"licenses/LICENSE"
	want := append([]string{metadata, licence, info + "WHEEL", info + "RECORD", info + "entry_points.txt"}, modules...)
	files := map[string]*zip.File{}
	for _, file := range archive.File {
		if files[file.Name] != nil || !slices.Contains(want, file.Name) {
			faults = append(faults, "unexpected: "+file.Name)
		}
		files[file.Name] = file
	}
	for _, name := range want {
		if files[name] == nil {
			faults = append(faults, "missing: "+name)
		}
	}

	if file := files[metadata]; file != nil {
		content, err := read(file)
		if err != nil {
			return faults, err
		}
		found, err := checkMetadata(root, version, content)
		faults = append(faults, found...)
		if err != nil {
			return faults, err
		}
	}
	if file := files[licence]; file != nil {
		content, err := read(file)
		if err != nil {
			return faults, err
		}
		source, err := os.ReadFile(filepath.Join(root, "LICENSE"))
		if err != nil {
			return faults, err
		}
		if !bytes.Equal(content, source) {
			faults = append(faults, licence+" is not the repository's LICENSE")
		}
	}
	if len(faults) == 0 {
		fmt.Fprintf(stdout, "wheelcheck: %s holds %d files\n", base, len(files))
	}
	return faults, nil
}

// checkMetadata returns what is wrong with the text of METADATA: fields like
// those of a mail, an empty line, and the README.
func checkMetadata(root, version string, content []byte) ([]string, error) {
	folder := filepath.Join(root, "lexers", "pygments")
	pins, err := os.ReadFile(filepath.Join(folder, "requirements-check.txt"))
	if err != nil {
		return nil, err
	}
	pin := pinnedPygments.FindSubmatch(pins)
	if pin == nil {
		return nil, fmt.Errorf("requirements-check.txt pins no Pygments version")
	}
	readme, err := os.ReadFile(filepath.Join(folder, "README.md"))
	if err != nil {
		return nil, err
	}

	reader := bufio.NewReader(bytes.NewReader(content))
	fields, err := textproto.NewReader(reader).ReadMIMEHeader()
	// Without a README the text ends after the fields, with no empty line.
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("METADATA: %w", err)
	}
	description, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	var faults []string
	for _, field := range []struct{ name, want string }{
		{"Name", "pygments-pcm"},
		{"Version", version},
		{"License-Expression", "MIT"},
		{"Requires-Python", ">=3.9"},
		{"Requires-Dist", "Pygments >=" + string(pin[1])},
	} {
		if got := strings.Join(fields.Values(field.name), ", "); got != field.want {
			faults = append(faults, fmt.Sprintf("METADATA: %s is %q, want %q", field.name, got, field.want))
		}
	}
	if strings.TrimSpace(string(description)) != strings.TrimSpace(string(readme)) {
		faults = append(faults, "METADATA: the description is not lexers/pygments/README.md")
	}
	return faults, nil
}

func read(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}
