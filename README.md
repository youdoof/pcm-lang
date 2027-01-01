# PCM Language Reference

PCM (Parameter Coded Measurement) is the scripting language used in ZEISS CALYPSO measurement plans. This reference describes PCM as it behaves in **ZEISS CALYPSO 2021**.

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

- [Read the reference on the website](https://youdoof.github.io/pcm-lang/), with a search, how-to guides and a page for each function.
- [Read it on GitHub](docs/reference/README.md), starting with comments, whitespace, names, and literals.
- [Browse the examples](examples/README.md) for copyable PCM and instructions on where to try it.
- [Check a script](#pcm-linter), [format one](#pcm-formatter), write PCM [in VS Code](#pcm-in-vs-code), or color it [in Notepad++](#pcm-in-notepad) or [with Pygments](#pcm-in-pygments).

You can read the reference and copy the examples without CALYPSO installed. The [contributor guide](CONTRIBUTING.md) explains how to report a mistake, propose a change, and check a claim with the 2021 manual or an installed build.

## PCM linter

`pcm-lint` checks scripts for ZEISS CALYPSO 2021 without executing them. Its
companion [`pcm-fmt`](#pcm-formatter) formats their whitespace. Both run
on Windows and Linux, each on Intel or AMD processors and on ARM ones, and need
no installer, administrator rights or CALYPSO.

### Download

[Install pcm-lint and pcm-fmt](docs/install.md) shows which file to download, how
to unpack it, and the first run on Windows and Linux.

### Use

Run `./pcm-lint --help` for the flags, the exit statuses, and a link to the
linter guide for that release; the guide, not `--help`, explains the checks.
The guide's [Compatibility section](docs/lint.md#compatibility) says what can change between releases.

Supply one or more file paths; the suffix can be anything or absent. Use `--`
before a name beginning with `-`, for example `./pcm-lint -- -setup`. A FILE of
`-` reads standard input. For a file named `-`, write `./-`. Files can
mix UTF-8 (including a BOM) and Windows-1252 in the same run.

By default the linter reports correctness errors, such as a missing block
terminator or a `for`/`next` index mismatch, and warnings about likely
mistakes, such as a quoted Boolean. Add
`--extra-warnings` for opt-in warnings, such as case-twin names or `and`/`or`
mixing. Add `--external-params` for advisories about reads that may depend
on values supplied outside the script and notes naming each statement the
advisory could not check. Add `--verbose` for coverage notes after each file's findings: the content lines read and skipped for unclosed quoting, blocks paired by kind and dropped as uncertain, and, when nothing in a non-empty file was recognized, a note saying so. The notes never change a finding, its order, or the exit status. The [linter guide](docs/lint.md) lists every check,
default and opt-in, with examples and the evidence behind it.
Findings go to stdout with physical line numbers, one per line as
`path:line: kind: message [check-name]`; the check name finds the check's
section in the guide. Notes carry no check name and follow a file's findings
in line order. The advisory follows the script's executed paths: statements a
pending `goto` suppresses never run, so they are not checked.
Usage and input failures go to stderr and give exit status `2`.
When all inputs are read successfully, the status is `1` if there is a
correctness error and `0` otherwise. Clean runs are silent. Silence only means no check fired: `pcm-lint` parses the script and evaluates its checks over the parse, so a file it cannot fully parse still gets every check its parse supports, and the verbose coverage notes report what a silent run saw.

### What it catches

The examples below are small enough to retype. Save a retyped script with CR LF
line ends: a bare line feed does not end a line in CALYPSO, so a file saved with
LF line ends also draws the
[`bare-line-feed`](docs/lint.md#bare-line-feed-error) error. Each output line is the exact
stdout of a run against the same-named fixture in
[`tools/acceptance/fixtures/`](tools/acceptance/fixtures/), which pins it.

A missing `endif` is an error and gives exit status `1`:

```pcm
if ready then
```

```text
readme-missing-endif.txt:1: error: Missing endif for this if block. [unclosed-block]
```

A `for` header and its `next` must name the same index:

```pcm
for i = 1 to 2
next j
```

```text
readme-next-mismatch.txt:2: error: Expected index i after next to match this for block. [next-index-mismatch]
```

A quoted Boolean stores the text, not the value, so it is a warning and keeps
exit status `0`:

```pcm
mode = "true"
```

```text
readme-quoted-boolean.txt:1: warning: The parameter holds the text "true", not a Boolean. Use true or false without quotes. [quoted-boolean]
```

A file that is not PCM at all stays silent by default. With `--verbose` the
coverage notes say what the scan saw, so silence is not mistaken for a clean
file:

```text
Dear colleague,
Please review the attached report.
```

```text
readme-not-pcm.txt: note: Coverage: read 2 lines; skipped 0 with unclosed quoting.
readme-not-pcm.txt: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.
readme-not-pcm.txt: note: No PCM block keywords or assignments recognized in this file.
```

## PCM formatter

`pcm-fmt` formats the whitespace of a script: the indentation, the spaces inside
a line, and the spaces at its end. It changes nothing else, and it leaves
whitespace alone wherever a space may change what the script does. It turns

```pcm
if ready==1 then
total=max( first,second )*2
endif
```

into

```pcm
if ready == 1 then
    total = max(first, second) * 2
endif
```

[Install it](docs/install.md) like the linter. The [formatter guide](docs/fmt.md) covers the style, the places
it never touches and why, the options and the exit statuses. Both tools share one
version number.

## PCM in VS Code

`pcm-lang-X.Y.Z.vsix` on the
[releases page](https://github.com/youdoof/pcm-lang/releases/latest) is an
extension for Visual Studio Code 1.100 or later. `X.Y.Z` is the version of the
release. It adds colors, completion, call hints and snippets for PCM scripts, and
underlines what [`pcm-lint`](#pcm-linter) finds as you type. It also formats
scripts with [`pcm-fmt`](#pcm-formatter). The extension includes both tools, for
Windows and Linux, so you need no other download.

The extension is not in the VS Code Marketplace. Its guide shows
[how to install and update it](editors/vscode/README.md#install-from-a-vsix-file).

Files that end in `.para` or `_pcm.txt` count as PCM. The extension's
[guide](editors/vscode/README.md) covers other `.txt` files, the settings,
formatting on save, and scripts with letters such as `ä` or `°`. Like the
Notepad++ files, the extension is outside the tools'
[compatibility promise](docs/lint.md#compatibility).

## PCM in Notepad++

`pcm-lang-notepadpp-X.Y.Z.zip` on the
[releases page](https://github.com/youdoof/pcm-lang/releases/latest) adds colors
and folding for PCM scripts to Notepad++ 8.2 or later, in light and dark mode.
`X.Y.Z` is the version of the release. Extract the zip and follow `INSTALL.txt`
inside: you import two files in Notepad++, with no administrator rights and no
restart. It was tested in Notepad++ 8.9.9.1. Files that end in `.para` are then colored. For a `.txt` script, choose
the language in the Language menu.

Completion of PCM names and call tips for the functions are optional. They go
into Notepad++'s own program folder, so they need administrator rights or a
portable copy.

The colors do not check a script; [`pcm-lint`](#pcm-linter) does. The files share
the version number of the tools, but not their
[compatibility promise](docs/lint.md#compatibility).

## PCM in Pygments

`pygments_pcm-X.Y.Z-py3-none-any.whl` on the
[releases page](https://github.com/youdoof/pcm-lang/releases/latest) adds PCM to
[Pygments](https://pygments.org/), the highlighter behind many Python
documentation tools. `X.Y.Z` is the version of the release. You need Python 3.9 or
later. The package is not on PyPI, so `pip` needs the file. Its
[guide](lexers/pygments/README.md) covers installing it, web pages, the `pcm-light` and `pcm-dark`
styles, and which file names count as PCM. Like the Notepad++ files, it does not
check a script and is outside the tools' compatibility promise.

## Build and test

From the repository root in a POSIX shell, with Bash and Go 1.24.0 or later (the version `go.mod`
names) installed, run the tests, then build both tools for each platform with the release flags, which
[`tools/release/build.sh`](tools/release/build.sh) holds:

```sh
go test -count=1 ./...
version=dev
for platform in windows/amd64 windows/arm64 linux/amd64 linux/arm64; do
  goos="${platform%/*}" goarch="${platform#*/}" exe=""
  if [ "$goos" = windows ]; then exe=.exe; fi
  for tool in pcm-lint pcm-fmt; do
    tools/release/build.sh "$goos" "$goarch" "$version" \
      "dist/$tool-$goos-$goarch/$tool$exe" "$tool"
  done
done
```

`--version` reports the value of `version`. A release build sets it to the tag;
`dev` is what a plain `go build` reports. The release flags leave out the symbol
table and debug data.

The Go tests launch a host-native build and check stdout, stderr, and exit status.
To smoke-test the release binaries of the linter, copy each executable and the two reference
scripts, [`core-syntax.para`](examples/core-syntax.para) and
[`if-missing-endif.para`](examples/if-missing-endif.para), into the same writable
folder on its target OS. From that folder, as a standard user, run:

```powershell
.\pcm-lint.exe core-syntax.para
$LASTEXITCODE
.\pcm-lint.exe if-missing-endif.para
$LASTEXITCODE
```

```sh
./pcm-lint core-syntax.para
echo $?
./pcm-lint if-missing-endif.para
echo $?
```

The first invocation is silent and exits `0`. The second exits `1` and writes
`if-missing-endif.para:2: error: Missing endif for this if block. [unclosed-block]` to stdout.
Both leave stderr empty. To test the formatter, run
`pcm-fmt --check core-syntax.para` there too: it is silent and exits `0`.
