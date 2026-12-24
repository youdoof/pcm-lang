# PCM Language Reference

PCM (Parameter Coded Measurement) is the scripting language used in ZEISS CALYPSO measurement plans. This reference describes PCM as it behaves in **ZEISS CALYPSO 2021**.

- [Read the PCM Language Reference](docs/reference/README.md), starting with comments, whitespace, names, and literals.
- [Browse the examples](examples/README.md) for copyable PCM and instructions on where to try it.

You can read the reference and copy the examples without CALYPSO installed. The [contributor guide](CONTRIBUTING.md) explains how to check claims using the optional 2021 manual or an installed build.

## PCM linter

`pcm-lint` checks scripts for ZEISS CALYPSO 2021 without executing them. It runs
on Windows, Linux and macOS, each on Intel or AMD 64-bit processors (`amd64`)
and on ARM ones (`arm64`). Put the executable in a folder you can write to and
run it from that folder. It needs no installer, administrator rights, `PATH`
change, separate runtime, or CALYPSO.

### Download

Get the latest version from the
[releases page](https://github.com/youdoof/pcm-lang/releases/latest) and take the
archive for your system:

| System | Processor | Archive |
| --- | --- | --- |
| Windows | Intel or AMD | `pcm-lint-windows-amd64.zip` |
| Windows | ARM | `pcm-lint-windows-arm64.zip` |
| Linux | Intel or AMD | `pcm-lint-linux-amd64.tar.gz` |
| Linux | ARM | `pcm-lint-linux-arm64.tar.gz` |
| macOS | Intel | `pcm-lint-darwin-amd64.tar.gz` |
| macOS | Apple silicon (M1 or later) | `pcm-lint-darwin-arm64.tar.gz` |

Releases up to v1.0.1 have only `pcm-lint-windows-amd64.zip` and
`pcm-lint-linux-amd64.tar.gz`. The other four archives come with the
next release; until then, [build the program yourself](#build-and-test).

Each archive holds only the executable; `SHA256SUMS.txt` on the release lets you
verify the download. On Windows, right-click the `.zip` and choose "Extract All".
On Linux and macOS, unpack the `.tar.gz` in a terminal, which keeps the program
executable:

```sh
tar -xzf pcm-lint-linux-amd64.tar.gz
```

The programs are built by GitHub Actions from the tagged source and are not
signed by a registered publisher, so your system may warn on the first run or
block it. If you trust the download:

- **Windows:** when SmartScreen warns, choose "More info" → "Run anyway".
- **macOS:** run `./pcm-lint --version` once and dismiss the warning. Within about
  an hour, open System Settings → Privacy & Security, scroll down to Security,
  click "Open Anyway" and enter your login password. Run the command again and
  confirm with "Open" if macOS asks. See
  [Apple's instructions](https://support.apple.com/en-us/102445).

Then check a script:

```powershell
.\pcm-lint.exe --external-params "C:\PCM jobs\setup.para" "C:\PCM jobs\probe.txt"
$LASTEXITCODE
```

```sh
./pcm-lint --external-params "./PCM jobs/setup.para" "./PCM jobs/probe.txt"
echo $?
```

Run `./pcm-lint --version` to see which release you have; it prints the
release tag, such as `pcm-lint v0.4.0`, or `pcm-lint dev` for a local build.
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

```text
if ready then
```

```text
readme-missing-endif.txt:1: error: Missing endif for this if block. [unclosed-block]
```

A `for` header and its `next` must name the same index:

```text
for i = 1 to 2
next j
```

```text
readme-next-mismatch.txt:2: error: Expected index i after next to match this for block. [next-index-mismatch]
```

A quoted Boolean stores the text, not the value, so it is a warning and keeps
exit status `0`:

```text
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

### Build and test

From the repository root in a POSIX shell with Go 1.24.0 or later (the version `go.mod` names),
run the tests, then build for each platform with the release flags:

```sh
go test -count=1 ./...
version=dev
for platform in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  goos="${platform%/*}" goarch="${platform#*/}" exe=""
  if [ "$goos" = windows ]; then exe=.exe; fi
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" GOAMD64=v1 go build \
    -buildvcs=false -trimpath -ldflags "-s -w -X main.version=$version" \
    -o "dist/pcm-lint-$goos-$goarch/pcm-lint$exe" ./cmd/pcm-lint
done
```

`--version` reports the value of `version`. A release build sets it to the tag;
`dev` is what a plain `go build` reports. `-s -w` leave out the symbol table and
debug data.

The Go tests launch a host-native build and check stdout, stderr, and exit status.
To smoke-test the release binaries, copy each executable and the two reference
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
Both leave stderr empty.
