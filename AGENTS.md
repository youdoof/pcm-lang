## Agent skills

- **Issue tracker:** Local markdown in `.scratch/`, read and written with `pocket`. See `docs/agents/issue-tracker.md`.
- **Triage labels:** `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.
- **Domain docs:** single-context repo. Read `GLOSSARY.md` and `docs/adr/`. See `docs/agents/domain.md`.
- **Release:** before tagging or publishing, follow `docs/agents/release.md`.

## Gates

Run `make verify` before calling any change done. The Makefile lists the chain. These are the parts that aren't obvious from reading it:

- `check-docs` requires each rule section in `docs/lint.md` to name a finding kind (`error`/`warning`) and carry exactly one evidence label or the unverified clause.
- `check-docs` also runs every example pair in `docs/lint.md` against a fresh build and fails unless stdout matches exactly. Flags follow the top-level section; an exception carries the marker documented at the top of the guide.
- `check-docs` runs every example in `docs/fmt.md` against a fresh `pcm-fmt` too: the formatted script on stdout, CR LF included, and the notes on stderr must match exactly. A script in that guide that is not part of an example fails. CI runs the examples of both guides on Windows as well.
- `test` ties the vocabulary pages in `docs/reference/` to the code. The word lists of the parser (`internal/syntax`) and the linter (`internal/lint`) must match `keywords.md`. Every sample in `tools/highlight/` must match the lexer and the vocabulary pages; the test names each place where highlighting differs from the linter on purpose.
- `test` also fails when a generated file is stale: `internal/lint/catalog_gen.go`, the VS Code grammar and completion data in `editors/vscode/`, the two Notepad++ language files, `editors/notepadpp/pcm-lang-light.xml` and `pcm-lang-dark.xml`, which also take their colours from `tools/highlight/palette.json`, the two Notepad++ completion files in `editors/notepadpp/autoCompletion/`, the word table of the Pygments lexer, `lexers/pygments/src/pygments_pcm/_words.py`, the colours of its two styles, `lexers/pygments/src/pygments_pcm/_colours.py`, which come from `tools/highlight/palette.json` alone, or the extension's table of guide sections, `editors/vscode/src/guide-anchors.ts`, which comes from the headings of `docs/lint.md`. `make generate` writes them all again. The generator, `cmd/catalogen`, refuses a malformed `builtins.md`, `keywords.md` or `attributes.md` and names the line, so a page edit can fail without a code change.
- `test` checks the VS Code snippets in `editors/vscode/snippets/`, which are written by hand. Every block in `keywords.md` needs one, `pcm-lint --extra-warnings` must find nothing in its default text, and `pcm-fmt` may only empty its blank lines.
- `cover` sets a statement-coverage floor each for `internal/lint` and `internal/format`, defined in the Makefile. Raise them as coverage grows. Never lower one to get a change through.
- `corpus` runs the built binary over `tools/corpus/`. Each fragment pins its findings exactly, so any unexpected or missing finding fails. It then runs `pcm-fmt` over the before-and-after pairs in `tools/fmt-corpus/` and over the same fragments: formatting twice must change nothing, and `pcm-lint` must report the same lines, kinds and check names before and after.
- `release-smoke` runs the acceptance suite in `tools/acceptance/` against a host-native build. Its manifest pins exact CLI output, so a CLI change fails it until the manifest is updated on purpose. Every check needs a case there: a test in `cmd/acceptcheck` fails when no case prints its name. `pcm-fmt` has its own suite in `tools/acceptance-fmt/`, run by the same command. CI also runs both against binaries built with the release flags: on Linux and Windows amd64 for `make premerge`, on all four platforms for `make tag-ready`.
- `check-scripts` tests `make tag-ready` and the scripts that CI and the release workflow build and test each platform with. It also checks that Go files in an installed `node_modules`, or in the `.venv` of `make check-pygments`, cannot fail `make verify`. For both workflows, `tools/release/platforms.sh` is the only list of platforms and runner labels, and `tools/release/build.sh` holds the build flags.
- `make corpus-real` reports drift against the Git-ignored real-world corpus in `.scratch/corpus/`. It never gates anything: harvested scripts are evidence, never fixtures.
- No gate in `make verify` needs a new dependency, Node included.

`make check-vscode` checks the VS Code extension in `editors/vscode/`. It installs from the lockfile there, type-checks, and runs the extension's tests in plain Node with a stand-in for the VS Code API, the samples in `tools/highlight/` included. The tests of the findings build `pcm-lint` and run it. The settings and editor defaults in `package.json` must be the ones that the tables in `editors/vscode/README.md` list, with the same values. `src/program.ts` must find a program for exactly the platforms in `tools/release/platforms.sh`. It needs Node 22.15 or later, so it is not part of `make verify`; CI runs it on Ubuntu and Windows. **When you change a surface, or something it reads, run that surface's check too.** The extension reads the vocabulary pages and the headings of `docs/lint.md`, through the generator, `tools/highlight/samples/`, and the output of `pcm-lint`.

`make check-pygments` checks the Pygments lexer, the package `pygments-pcm` in `lexers/pygments/`. It installs the package into a virtual environment in `lexers/pygments/.venv/`, which Git ignores, with the versions pinned in `requirements-check.txt`. Then it runs the package's `unittest` tests against that installed copy: the samples in `tools/highlight/`, the lookup by the alias `pcm` and by file name, that no text is lost, and the styles `pcm-light` and `pcm-dark` against `tools/highlight/palette.json`. It needs Python 3.9 or later with `venv`, and the network, so it is not part of `make verify`; CI runs it on Ubuntu with Python 3.9 and the newest stable version, which `ci.yml` names. `PYTHON=python3.9` picks another Python. The package reads the vocabulary pages and the palette, through the generator, and its tests read `tools/highlight/samples/`. Its version stays the placeholder `0.0.0`. The release workflow does not include it yet.

`make vsix TAG=vX.Y.Z` packages the extension as `dist/pcm-lang-X.Y.Z.vsix`, with one `pcm-lint` per release platform; without a tag it stamps the placeholder `v0.0.0`. `cmd/vsixcheck` then fails it when a file the extension needs is missing, a file is unexpected, or a program is wrong for its platform or tag. A new kind of `contributes` file needs a line there and in `tools/release/vsix.sh`. CI runs it on Ubuntu. Run it on Linux: Windows cannot mark the Linux programs executable. The release workflow does not include it yet.

`make notepadpp-zip TAG=vX.Y.Z` builds the zip for Notepad++ users as `dist/pcm-lang-notepadpp-X.Y.Z.zip`; without a tag it stamps the placeholder `v0.0.0`. It needs only Go. `cmd/notepadpack` packs everything in `editors/notepadpp/`, the licence, and `tools/highlight/samples/` with each sample renamed to `.para`, and writes the version into the install notes, `editors/notepadpp/INSTALL.txt`. It fails when a file is missing or unexpected, or when a completion file has no language of the same name, or when a sample has no item in the manual checklist, `editors/notepadpp/CHECKLIST.txt`. The checklist describes each sample line by line: when you change a sample, a colour or a fold word, update its item, because no test compares them. To ship another file, put it in `editors/notepadpp/` and add it to `shipped` in `cmd/notepadpack/main.go`. `make verify` tests the packing. The release workflow does not include it yet.

`make pygments-wheel TAG=vX.Y.Z` builds the wheel of the Pygments lexer as `dist/pygments_pcm-X.Y.Z-py3-none-any.whl`; without a tag it stamps the placeholder version. `tools/release/pygments-wheel.sh` builds it in a temporary folder, with the licence copied in. `cmd/wheelcheck` then fails it when a file is missing or unexpected, when its version is not the tag's, or when its metadata does not name the licence, Python 3.9 or later, and as the oldest Pygments the version pinned in `lexers/pygments/requirements-check.txt`. Last, the wheel is installed into a new virtual environment with that Pygments, and the package's tests run there, `pygmentize` with both styles included. A wheel that fails never reaches `dist/`. A new module needs a line in `modules` in `cmd/wheelcheck/main.go`. It needs Go, the network and Python 3.9 or later with `venv`; `PYTHON=python3.9` picks another Python. CI runs it on Ubuntu, with both Python versions of `check-pygments`. The release workflow does not include it yet.

Before merging a branch to `master`, run `make premerge`. It pushes the branch to the private CI mirror (remote `mirror`) and waits for its CI run, which covers Linux and Windows amd64 only. All four platforms, ARM included, run in `make tag-ready`. CI runs only on the mirror: pushes to origin run none, and a release run tests its tagged commit itself. Push `master` to origin after every merge.

Hooks live in `.githooks/`. After a fresh clone, run `git config core.hooksPath .githooks`. Both hooks first call an optional machine-local public-surface guard. The pre-push guard allows only `master` and `v*` tags to origin and blocks tag deletion.

## Ratchet ledger

**Green** means observed on a real run: CI, a release run, or a local gate. A path that is wired but has never completed a real run is *wired, unexercised*. Raise it to green only after you observe it.

- format, vet: green
- tests: green. `cmd/pcm-lint` holds the CLI fixtures (the contract layer). `internal/lint` holds in-package table tests (176 functions / 1726 subtests, 2026-12-21).
- CI: green on ubuntu-latest and windows-latest (run 48696942983, 2026-12-11)
- acceptance, verbose coverage: green on ubuntu-latest and windows-latest via `cmd/acceptcheck` (run 49153464371, 2026-12-13)
- corpus: green in CI on ubuntu-latest (run 49057691903, 2026-12-13)
- CI acceptance with release build flags and stamped version; least-privilege tokens, concurrency, timeouts and SHA-pinned actions: green on ubuntu-latest and windows-latest (run 49152861393, 2026-12-13)
- pre-merge CI on the private mirror (`make premerge`): green on ubuntu-latest and windows-latest (2026-12-13)
- `make verify` in the release run, draft release with `--verify-tag`: green (release run 49162053398, v0.4.0, 2026-12-13)
- release run without the CI-green gate job, its jobs limited to the public repository: green (release runs 49537922225, v0.5.0, and 49704988645, v0.6.0, 2026-12-15)
- `make tag-ready` (CI dispatched on the mirror's `master` at the exact commit to tag): green on ubuntu-latest and windows-latest (run 49800391452, 2026-12-16). Its offline checks (`check-scripts`, in `make verify`): green locally (2026-12-24)
- acceptance of both tools on linux/arm64 and windows/arm64, in the CI run `make tag-ready` dispatches: *wired, unexercised*
- CI builds with `-s -w` through `tools/release/build.sh`, and the check that a runner is the platform its job names: green in CI on linux/amd64 and windows/amd64 (run 51670182117, 2026-12-24)
- four-platform release run (each program built and accepted on its own system, four archives from `cmd/releasepack`, the archive check): *wired, unexercised*. The packaging and archive check commands ran locally on real builds (2026-12-24).
- `pcm-fmt` gates (acceptance, corpus pairs, linter agreement, coverage floor): green in CI, acceptance on ubuntu-latest and windows-latest (run 51275257785, 2026-12-23). The release workflow leaves `pcm-fmt` out on purpose.
- `docs/fmt.md` examples (`check-docs`): green in CI on ubuntu-latest and windows-latest (run 51336087408, 2026-12-23)
- vocabulary pages against the parser's and linter's word lists, `tools/highlight/` samples and palette, `catalogen` page checks: green locally (`make verify`, 2026-12-24)
- `make check-vscode` (types, stand-in tests, grammar against the shared samples, findings of a real `pcm-lint`): green in CI on ubuntu-latest and windows-latest (run 51681850166, 2026-12-24)
- `make check-pygments` (shared samples, lookup by alias and file name, no lost text, both styles against the palette): green locally on Linux with Python 3.9.25 and 3.15.2 (2026-12-24). Its CI job, on ubuntu-latest: *wired, unexercised*
- `make pygments-wheel` (files, version stamp, metadata, install into a new environment, the package's tests against the installed wheel): green locally on Linux with Python 3.9.25 and 3.15.2, with a tag and without (2026-12-24), and the Go tests of `cmd/wheelcheck` in `make verify`. Its CI step, on ubuntu-latest: *wired, unexercised*
- Notepad++ language files, `editors/notepadpp/` (slots, colours, fold words, no word in two groups, stale check): green locally (`make verify`, 2026-12-24). Never opened in a running Notepad++.
- `make notepadpp-zip` (files, version stamp, language and completion names, a checklist item per sample): green locally on Linux, and its Go tests in `make verify` (2026-12-24). Never installed in a running Notepad++, and the checklist has never been run.
- `make vsix` (four programs, stamps, package check): green locally on Linux; the package was installed in a throwaway VS Code profile on linux/amd64 and its `pcm-lint` ran (2026-12-24). Its CI step: green on ubuntu-latest (run 51681850166, 2026-12-24)

## Known debts

These are follow-up candidates. Don't fix them silently. Each one gets its own ticket.

- Text slots: a case line with a match that does not parse, any condition slot the parser rejects (or an `if` header with text after `then`), and a `for` header the verdict faults or that holds a name like `a$b` still go through the masked scan for the string-index and expression-shape checks. A condition slot that parses, a sound `for` header's fields, and a case line's matches are read from their trees; a `goto` line is never read as an expression. The read advisory reads the same trees, and a slot with no tree is its per-stop note.
- A slot that holds a name with `$`, `:` or a comma (`a$b`) gets a verdict and no tree, so the tree checks and the read advisory skip it. Giving it a tree adds findings, so it waits for a minor release.
- A parse failure in the target-index slot is recorded as a limitation and not reported.

## Conventions the gates cannot catch

- Code changes go test-first, red before green, one slice at a time (the `tdd` skill). Write the expected findings first: a `tools/corpus/` fragment's `// expect:` lines, then `Analyze` table cases in `internal/lint`. For the formatter, a `tools/fmt-corpus/` pair, then `Format` table cases in `internal/format`. Write each one before the code that produces it. Add a helper's unit test only for a branch `Analyze` cannot reach. The coverage floor catches missing tests, not tests written after the code.
- Evidence labels follow `docs/reference/README.md`, which owns the label names. Whether a label fits its claim is a judgment call.
- The public-surface check only knows its pattern list. Never paste material from `sources/` or `.scratch/` verbatim onto a public surface: this repo's GitHub remote, its issues and PRs, or any document shared off this machine.
