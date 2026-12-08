# PCM Language Reference

PCM (Parameter Coded Measurement) is the scripting language used in ZEISS CALYPSO measurement plans. This reference describes PCM as it behaves in **ZEISS CALYPSO 2021**.

- [Read the PCM Language Reference](docs/reference/README.md), starting with comments, whitespace, names, and literals.
- [Browse the examples](examples/README.md) for copyable PCM and instructions on where to try it.

You can read the reference and copy the examples without CALYPSO installed. The [contributor guide](CONTRIBUTING.md) explains how to check claims using the optional 2021 manual or an installed build.

## PCM linter

`pcm-lint` checks scripts for ZEISS CALYPSO 2021 without executing them. Use
`pcm-lint.exe` on Windows 11 x64 or `pcm-lint` on Ubuntu 24.04 LTS x64. Put the
executable in a folder you can write to and run it from that folder. It needs
no installer, administrator rights, `PATH` change, separate runtime, or CALYPSO.

### Download

Get the latest version from the
[releases page](https://github.com/youdoof/pcm-lang/releases/latest):
`pcm-lint-windows-amd64.zip` for Windows or `pcm-lint-linux-amd64.tar.gz` for
Linux. Each archive contains the executable; `SHA256SUMS.txt` on the release
lets you verify the download. On Linux, mark the extracted file executable
with `chmod +x pcm-lint`. The binaries are built by GitHub Actions from the
tagged source and are unsigned, so Windows SmartScreen may warn on first run;
choose "More info" → "Run anyway".

```powershell
.\pcm-lint.exe --external-params "C:\PCM jobs\setup.para" "C:\PCM jobs\probe.txt"
$LASTEXITCODE
```

```sh
./pcm-lint --external-params "./PCM jobs/setup.para" "./PCM jobs/probe.txt"
echo $?
```

Supply one or more file paths; the suffix can be anything or absent. Use `--`
before a name beginning with `-`, for example `./pcm-lint -- -setup`. Files can
mix UTF-8 (including a BOM) and Windows-1252 in the same run.

By default the linter reports missing block terminators, malformed block headers, `caseElse` with no `case`, `for` and `next` index mismatches, digit-leading and two-name assignment targets, unterminated string literals, string-literal indices, unbalanced parentheses, and precedence warnings about `step 0`, a reassigned loop index, a quoted Boolean, and a comparison mixed with unparenthesized `+` or `-`. Add
`--extra-warnings` for warnings about case-twin names, `and`/`or` mixing, and
chained `**`. Add `--external-params` for advisories about reads that may depend
on values supplied outside the script and notes naming each statement the
advisory could not check. The [linter guide](docs/lint.md) describes every check
with examples and the evidence behind it.
Findings go to stdout with physical line numbers; notes follow a file's findings
in line order, and a recognized `goto` skips the advisory for the whole file.
Usage and input failures go to stderr and give exit status `2`.
When all inputs are read successfully, the status is `1` if there is a
correctness error and `0` otherwise. Clean runs are silent. Silence only means no check fired: the linter has no PCM parser, so a file it does not understand also exits `0` with no output.

### Build and test

From the repository root in a POSIX shell with Go 1.24.4:

```sh
go test -count=1 ./...
release=dist
mkdir -p "$release/ubuntu-24.04-x64" "$release/windows-11-x64"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build \
  -buildvcs=false -trimpath -o "$release/ubuntu-24.04-x64/pcm-lint" ./cmd/pcm-lint
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOAMD64=v1 go build \
  -buildvcs=false -trimpath -o "$release/windows-11-x64/pcm-lint.exe" ./cmd/pcm-lint
```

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
`if-missing-endif.para:2: error: Missing endif for this if block.` to stdout.
Both leave stderr empty.
