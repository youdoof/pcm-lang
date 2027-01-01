// Command vsixcheck checks a packaged VS Code extension.
//
// Usage:
//
//	vsixcheck --platforms "$(tools/release/platforms.sh all)" --extension editors/vscode --tag vX.Y.Z FILE.vsix
//
// The package must hold exactly the files the extension needs at run time:
// those its manifest names, one compiled file per source file, the licence, the
// README, the changelog, and a pcm-lint and a pcm-fmt for each platform. Each program must be
// the tool its name says, built for its platform and, outside Windows, be
// executable. The manifest must hold the tag's version, and each program must be
// stamped with the tag: the programs for this system are run, and the others
// searched for it. A new kind of contribution in the manifest needs a line in
// expected.
package main

import (
	"archive/zip"
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// tools are the programs the package holds for each platform.
var tools = []string{"pcm-lint", "pcm-fmt"}

// platform is one entry of the list tools/release/platforms.sh prints. Exe is
// the file name suffix of a program there.
type platform struct {
	Goos, Goarch, Exe string
}

// program returns where the package holds a tool for p. The extension looks
// for it there: see editors/vscode/src/program.ts.
func (p platform) program(tool string) string {
	return fmt.Sprintf("extension/bin/%s-%s/%s%s", p.Goos, p.Goarch, tool, p.Exe)
}

type manifest struct {
	Version     string
	Main, Icon  string
	Contributes struct {
		Languages []struct{ Configuration string }
		Grammars  []struct{ Path string }
		Snippets  []struct{ Path string }
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vsixcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	list := flags.String("platforms", "", "platforms the package covers, as JSON")
	extension := flags.String("extension", "", "the extension's source folder")
	tag := flags.String("tag", "", "release tag the package is built for")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *list == "" || *extension == "" || *tag == "" || flags.NArg() != 1 {
		fmt.Fprintln(stderr, "vsixcheck: --platforms, --extension, --tag and one .vsix file are required")
		return 2
	}
	faults, err := check(*list, *extension, *tag, flags.Arg(0), stdout)
	if err != nil {
		faults = append(faults, err.Error())
	}
	for _, fault := range faults {
		fmt.Fprintf(stderr, "vsixcheck: %s\n", fault)
	}
	if len(faults) > 0 {
		return 1
	}
	return 0
}

// check returns what is wrong with the package, or an error if it cannot tell.
// It describes a sound package on stdout.
func check(list, extension, tag, vsix string, stdout io.Writer) ([]string, error) {
	var platforms []platform
	if err := json.Unmarshal([]byte(list), &platforms); err != nil {
		return nil, fmt.Errorf("--platforms: %w", err)
	}
	want, err := expected(platforms, extension)
	if err != nil {
		return nil, err
	}
	archive, err := zip.OpenReader(vsix)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	var faults []string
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

	if file := files["extension/package.json"]; file != nil {
		content, err := read(file)
		if err != nil {
			return faults, err
		}
		var shipped manifest
		if err := json.Unmarshal(content, &shipped); err != nil {
			return faults, fmt.Errorf("%s: %w", file.Name, err)
		}
		if version := strings.TrimPrefix(tag, "v"); shipped.Version != version {
			faults = append(faults, fmt.Sprintf("%s: version %q, want %q", file.Name, shipped.Version, version))
		}
	}
	for _, p := range platforms {
		for _, tool := range tools {
			file := files[p.program(tool)]
			if file == nil {
				continue
			}
			fault, err := checkProgram(tool, p, tag, file)
			if err != nil {
				return faults, err
			}
			if fault != "" {
				faults = append(faults, file.Name+": "+fault)
			}
		}
	}
	if len(faults) > 0 {
		return faults, nil
	}
	info, err := os.Stat(vsix)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(stdout, "vsixcheck: %s holds %d files, with %s for %d platforms, %.1f MB\n",
		filepath.Base(vsix), len(files), strings.Join(tools, " and "), len(platforms), float64(info.Size())/1e6)
	return nil, nil
}

// expected lists the files the package must hold, by the names vsce gives them.
func expected(platforms []platform, extension string) ([]string, error) {
	names := []string{
		"[Content_Types].xml",
		"extension.vsixmanifest",
		"extension/package.json",
		"extension/LICENSE.txt",
		"extension/readme.md",
		"extension/changelog.md",
	}

	content, err := os.ReadFile(filepath.Join(extension, "package.json"))
	if err != nil {
		return nil, err
	}
	var source manifest
	if err := json.Unmarshal(content, &source); err != nil {
		return nil, fmt.Errorf("package.json: %w", err)
	}
	named := []string{source.Main, source.Icon}
	for _, language := range source.Contributes.Languages {
		named = append(named, language.Configuration)
	}
	for _, grammar := range source.Contributes.Grammars {
		named = append(named, grammar.Path)
	}
	for _, snippets := range source.Contributes.Snippets {
		named = append(named, snippets.Path)
	}
	for _, name := range named {
		if name != "" {
			names = append(names, path.Join("extension", name))
		}
	}

	modules, err := os.ReadDir(filepath.Join(extension, "src"))
	if err != nil {
		return nil, err
	}
	for _, module := range modules {
		name := module.Name()
		if base, found := strings.CutSuffix(name, ".ts"); found {
			name = base + ".js"
		}
		names = append(names, "extension/out/src/"+name)
	}

	for _, p := range platforms {
		for _, tool := range tools {
			names = append(names, p.program(tool))
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// checkProgram returns what is wrong with the tool's program for p, or "".
func checkProgram(tool string, p platform, tag string, file *zip.File) (string, error) {
	program, err := read(file)
	if err != nil {
		return "", err
	}
	info, err := buildinfo.Read(bytes.NewReader(program))
	if err != nil {
		return "not a Go program", nil
	}
	if is := path.Base(info.Path); is != tool {
		return "is " + is, nil
	}
	settings := map[string]string{}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if settings["GOOS"] != p.Goos || settings["GOARCH"] != p.Goarch {
		return fmt.Sprintf("built for %s/%s", settings["GOOS"], settings["GOARCH"]), nil
	}
	// VS Code gives an installed file the mode the package records.
	if p.Goos != "windows" && file.Mode()&0o111 != 0o111 {
		return "not executable", nil
	}
	if p.Goos != runtime.GOOS || p.Goarch != runtime.GOARCH {
		// This system cannot run it. Go's linker ends a string that -X sets with
		// a zero byte, unlike the strings in the code, so neither a longer
		// version nor a message that names the tag passes for the stamp.
		if !bytes.Contains(program, []byte(tag+"\x00")) {
			return "not stamped " + tag, nil
		}
		return "", nil
	}

	dir, err := os.MkdirTemp("", "vsixcheck")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	installed := filepath.Join(dir, tool+p.Exe)
	if err := os.WriteFile(installed, program, 0o755); err != nil {
		return "", err
	}
	output, err := exec.Command(installed, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", file.Name, err)
	}
	if got, want := strings.TrimSpace(string(output)), tool+" "+tag; got != want {
		return fmt.Sprintf("--version prints %q, want %q", got, want), nil
	}
	return "", nil
}

func read(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}
