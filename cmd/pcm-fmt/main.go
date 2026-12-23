// Command pcm-fmt formats the whitespace of PCM scripts.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"pcm-lang/internal/format"
	"pcm-lang/internal/source"
)

const usageLine = "Usage: pcm-fmt [--write | --check] [--indent N] [--help] [--version] [--] FILE..."

const usage = usageLine + `

pcm-fmt formats the whitespace of PCM scripts for ZEISS CALYPSO 2021. It changes whitespace only where that does not change what the script does. Without --write or --check it takes one file and prints the formatted script.

A FILE of - reads standard input.

Options:
  --write
        Rewrite each file that changes, instead of printing it.
  --check
        List the files that would change, one path per line, and write nothing.
  --indent N
        Indent each block by N spaces, 1 to 100, instead of 4.
  --help
        Print this help and exit.
  --version
        Print the version and exit.
  --
        End the options, so a file name after it may start with a dash.

Exit status: 0 on success, 1 if --check found a file that would change, 2 on a usage, input or formatting failure (2 wins).`

// version is stamped at release time with -ldflags "-X main.version=<tag>";
// an unstamped build reports dev.
var version = "dev"

var (
	errHelp    = errors.New("help requested")
	errVersion = errors.New("version requested")
	errIndent  = errors.New("--indent needs a whole number from 1 to 100.")
)

// maxIndent bounds --indent, so a slip of the hand cannot ask for more spaces
// than memory holds.
const maxIndent = 100

// stdinPath is the file argument that stands for standard input.
const stdinPath = "-"

type options struct {
	write, check bool
	indent       int
	paths        []string
}

// formatter is format.Format, or a stand-in for it in a test.
type formatter func(script string, indent int) (string, []format.Note, error)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, format.Format))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, format formatter) int {
	opts, err := parseArguments(args)
	switch {
	case errors.Is(err, errHelp):
		fmt.Fprintln(stdout, usage)
		return 0
	case errors.Is(err, errVersion):
		fmt.Fprintf(stdout, "pcm-fmt %s\n", version)
		return 0
	case err != nil:
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usageLine)
		return 2
	}

	status := 0
	for _, path := range opts.paths {
		changed, err := formatFile(path, opts, stdin, stdout, stderr, format)
		if err != nil {
			fmt.Fprintf(stderr, "%s: error: %s\n", path, err)
			status = 2
		}
		if changed && opts.check {
			fmt.Fprintln(stdout, path)
			status = max(status, 1)
		}
	}
	return status
}

// formatFile formats one file and prints or writes the result as the options
// ask. It reports whether formatting changes the file.
func formatFile(path string, opts options, stdin io.Reader, stdout, stderr io.Writer, format formatter) (changed bool, err error) {
	script, encoding, err := read(path, stdin)
	if err != nil {
		return false, err
	}
	formatted, notes, err := format(script, opts.indent)
	if err != nil {
		return false, err
	}
	for _, note := range notes {
		fmt.Fprintf(stderr, "%s:%d: note: %s\n", path, note.Line, note.Message)
	}
	changed = formatted != script
	switch {
	case opts.write && changed:
		err = replaceFile(path, encoding.Encode(script), encoding.Encode(formatted))
	case !opts.write && !opts.check:
		if _, err = stdout.Write(encoding.Encode(formatted)); err != nil {
			err = fmt.Errorf("Cannot write output: %v.", err)
		}
	}
	return changed, err
}

func read(path string, stdin io.Reader) (string, source.Encoding, error) {
	if path != stdinPath {
		return source.ReadFile(path)
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return "", source.Encoding{}, fmt.Errorf("Cannot read standard input: %v.", err)
	}
	return source.Decode(data)
}

func parseArguments(args []string) (options, error) {
	opts := options{indent: format.DefaultIndent}
	inOptions := true
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case !inOptions || arg == stdinPath || !strings.HasPrefix(arg, "-"):
			opts.paths = append(opts.paths, arg)
		case arg == "--":
			inOptions = false
		case arg == "--help":
			return options{}, errHelp
		case arg == "--version":
			return options{}, errVersion
		case arg == "--write":
			opts.write = true
		case arg == "--check":
			opts.check = true
		case arg == "--indent":
			if i++; i == len(args) {
				return options{}, errIndent
			}
			width, err := strconv.Atoi(args[i])
			if err != nil || width < 1 || width > maxIndent {
				return options{}, errIndent
			}
			opts.indent = width
		default:
			return options{}, fmt.Errorf("Unknown option %q.", arg)
		}
	}
	switch {
	case len(opts.paths) == 0:
		return options{}, errors.New("No input files supplied.")
	case opts.write && opts.check:
		return options{}, errors.New("--write and --check cannot be used together.")
	case !opts.write && !opts.check && len(opts.paths) > 1:
		return options{}, errors.New("Only one file can be printed. Use --write or --check for more than one.")
	}
	if opts.write {
		for _, path := range opts.paths {
			if path == stdinPath {
				return options{}, errors.New("--write needs a file to write to, and - is standard input.")
			}
		}
	}
	return opts, nil
}
