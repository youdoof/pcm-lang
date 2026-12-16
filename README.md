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

Run `./pcm-lint --version` to see which release you have; it prints the
release tag, such as `pcm-lint v0.4.0`, or `pcm-lint dev` for a local build.

Supply one or more file paths; the suffix can be anything or absent. Use `--`
before a name beginning with `-`, for example `./pcm-lint -- -setup`. Files can
mix UTF-8 (including a BOM) and Windows-1252 in the same run.

By default the linter reports missing block terminators, function definitions with no `defineFunctionEnd`, `for`/`next` index mismatches, malformed `next` closers, a `next` with no open `for`, malformed block headers, malformed `for` headers (a start, end or step value missing or not one expression), `if`, `until` and `selectCase` conditions that are not one expression, text after an `else`, `endif`, or `repeat` keyword on its own line, `caseElse` with no `case`, broken case structure (a branch after `caseElse`, a reversed `to` range, a statement outside a case branch, and the like), case comparisons written without `is`, calls to unknown or miscased function names, stray or wrong-kind closers named from the parsed nesting, `elseif` lines, bare non-Boolean conditions, single-`=` conditions, `goto` lines without one destination or whose destination no label spells, digit-leading, two-name, and signed (`+` or `-`) assignment targets, command lines whose first `=` splits them other than they read (a statement-level `==`, `>=` or `<=`, a second `=`, or a quote or `(` before the `=`), operator characters written together that spell no operator (such as `2*-3`, `><`, or a compound `+=`), numbers written with a comma (such as `12,5`), malformed value expressions, unterminated string literals, string-literal indices, unbalanced groups, a minus after an operator (such as `a >= -1`), an operator that takes an unparenthesized comparison, `and` or `or` on its left (such as `a > 0 and b > 0`), a case bound with an unparenthesized operator, a `not` after an operator, an `and` or `or` glued to the text on its left, a second bracket pair on a name or a bracket pair after a call, a number written with a signed exponent or a leading decimal point inside an expression (such as `1e-5 + x` or `.5 + x`), and warnings about an `else`, `endif` or `then` spelled in another case (such as `ENDIF`), quoted text that unbalances the group around it, `step 0`, a `for` range written from a higher plain number to a lower one with no negative step, a reassigned loop index, a `for` header whose split at the first `to` or `step` lands inside a name or quoted text, a quoted Boolean, a fractional literal index, a duplicate case value, quoted text holding a comma in a case match list, a `defineFunctionEnd` that sits inside a block of the definition's body, a `goto` whose only matching labels sit in a block it cannot reach, a jump back that a repeated label misreads, a top-level jump back with no `goto` between it and its label, a `goto` that leaves a `repeat` body, a `not` in front of an unparenthesized comparison or arithmetic, quoted text as an operand of `-`, `*`, `/` or `**`, and a comparison with an unparenthesized `+` or `-` on its left. Add
`--extra-warnings` for warnings about case-twin names, `and`/`or` mixing,
chained `**`, keyword-prefixed
names, keywords used as names, and surplus closers. Add `--external-params` for advisories about reads that may depend
on values supplied outside the script and notes naming each statement the
advisory could not check. Add `--verbose` for coverage notes after each file's findings: the content lines read and skipped for unclosed quoting, blocks paired by kind and dropped as uncertain, and, when nothing in a non-empty file was recognized, a note saying so. The notes never change a finding, its order, or the exit status. The [linter guide](docs/lint.md) describes every check
with examples and the evidence behind it.
Findings go to stdout with physical line numbers; notes follow a file's findings
in line order. The advisory follows the script's executed paths: statements a
pending `goto` suppresses never run, so they are not checked.
Usage and input failures go to stderr and give exit status `2`.
When all inputs are read successfully, the status is `1` if there is a
correctness error and `0` otherwise. Clean runs are silent. Silence only means no check fired: `pcm-lint` parses the script and evaluates its checks over the parse, so a file it cannot fully parse still gets every check its parse supports, and the verbose coverage notes report what a silent run saw.

### What it catches

The examples below are small enough to retype. Each output line is the exact
stdout of a run against the same-named fixture in
[`tools/acceptance/fixtures/`](tools/acceptance/fixtures/), which pins it.

A missing `endif` is an error and gives exit status `1`:

```text
if ready then
```

```text
readme-missing-endif.txt:1: error: Missing endif for this if block.
```

A `for` header and its `next` must name the same index:

```text
for i = 1 to 2
next j
```

```text
readme-next-mismatch.txt:2: error: Expected index i after next to match this for block.
```

A quoted Boolean stores the text, not the value, so it is a warning and keeps
exit status `0`:

```text
mode = "true"
```

```text
readme-quoted-boolean.txt:1: warning: The parameter holds the text "true", not a Boolean. Use true or false without quotes.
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

From the repository root in a POSIX shell with Go 1.24.0 or later (the version `go.mod` names):

```sh
go test -count=1 ./...
release=dist
mkdir -p "$release/ubuntu-24.04-x64" "$release/windows-11-x64"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build \
  -buildvcs=false -trimpath -o "$release/ubuntu-24.04-x64/pcm-lint" ./cmd/pcm-lint
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOAMD64=v1 go build \
  -buildvcs=false -trimpath -o "$release/windows-11-x64/pcm-lint.exe" ./cmd/pcm-lint
```

A release build adds `-ldflags "-X main.version=<tag>"` so `--version` reports
the tag; without it the binary reports `dev`.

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
