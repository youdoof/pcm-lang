# Gates

What the gates' own files don't say. Each target's comment in the `Makefile` says what it runs and needs, and the comment at the top of each command in `cmd/` says what that command checks. Which check a change calls for is in `AGENTS.md`.

## In `make verify`

No gate here may need a dependency beyond Go and Bash.

- **`ratchet`** needs Git history: a clone without `origin/master` fails, and so does a CI checkout without `fetch-depth: 0`. In CI, `origin` is the mirror, whose `master` moves only with `make tag-ready`, so CI may compare with an older commit than the local run does. The comment at the top of `cmd/ratchetcheck/main.go` lists what it compares. It cannot see a loosening inside a gate, such as a deleted test case or a changed recipe, so review those by eye. For a new way to silence a gate, add a pattern to `suppressions` there.
- **`check-docs`** has four parts:
  - The shape of `docs/lint.md`: each rule section names a finding kind (`error` or `warning`) and carries exactly one of the four bold evidence labels or, without one, a statement that starts with `**Not verified:**`. A section runs to the next heading of the same level or a larger one. The old clause `(not verified on an installed 2021 build)` still counts in a section that is not rewritten.
  - The examples of `docs/lint.md` and `docs/fmt.md`, run against a fresh build. Output must match exactly, in `docs/fmt.md` the CR LF line ends and the notes on stderr too. The comment at the top of `docs/lint.md` explains its flags, tags and markers. In `docs/fmt.md`, tag a script `pcm`, before and after formatting, and the notes `text`; a script there that is not part of an example fails.
  - Every script in `examples/`, `docs/reference/` and `site/content/`: `pcm-fmt` leaves it unchanged without a note, and `pcm-lint --extra-warnings --external-params` finds nothing. The comment at the top of `cmd/docscheck/published.go` describes the markers for a mistake on purpose, for output and for a block that is not a script. A marker for an expected finding also accounts for one `pcm-fmt` note on its line. Put scripts in column-0 `pcm` blocks.
  - Every published page that `tools/ratchet/pages-to-do.txt` does not name: run dates, build numbers, labels and the links to and from the evidence files. The comment at the top of `cmd/docscheck/pages.go` lists the rules, and `Pages` in `internal/todo` says which files are published pages. `CONTRIBUTING.md`, "Take a rewritten page off the list", is for writers.
- **`test`** also compares files with each other, so an edit to a page can fail it without a code change:
  - Word lists: those of `internal/syntax` and `internal/lint` must match `docs/reference/keywords.md`, and every sample in `tools/highlight/` must match the lexer and the vocabulary pages.
  - Generated files: a stale one fails, and `make generate` writes them all. `outputs` in `cmd/catalogen/main.go` lists them. The generator refuses a malformed vocabulary page and names the line.
  - `functions/<name>.md`, `other-names.md` and `function-groups.md` in `docs/reference/`: the form is in `CONTRIBUTING.md`, "Say more about one function". A file that `tools/ratchet/pages-to-do.txt` names need not be complete; `internal/vocabulary/complete.go` holds what is checked for every other.
  - VS Code snippets, which are written by hand: every block in `keywords.md` needs one, `pcm-lint --extra-warnings` must find nothing in its default text, and `pcm-fmt` may only empty its blank lines.
- **`check-scripts`** tests `make tag-ready` and the scripts that CI and the release workflow share. `tools/release/platforms.sh` is the only list of platforms and runner labels, and `tools/release/build.sh` holds the build flags. A job that needs no particular platform names `ubuntu-latest` itself. Only the `pygments` jobs name another label; a comment in `ci.yml` says why.
- **`corpus`** pins the findings of each fragment exactly, then checks `pcm-fmt`. See `tools/corpus/README.md` and `tools/fmt-corpus/README.md`.
- **`release-smoke`** pins exact CLI output, so a CLI change fails it until you update the manifest on purpose. Every check needs a case in `tools/acceptance/`: a test in `cmd/acceptcheck` fails when no case prints its name.

`make corpus-real` only reports drift against the local corpus. It gates nothing.

## The other checks

- **`check-lint`:** the linters and their checksums are pinned in `tools/lint/tool.sh`. Their settings are `staticcheck.conf`, `.shellcheckrc`, `biome.json` and `lexers/pygments/ruff.toml`, and `ratchet` guards all four. JSON allows no comments, so the reasons for the rules that `biome.json` turns off are here:
  - `noNonNullAssertion`: the strict option `noUncheckedIndexedAccess` makes `!` the way to say that an index is in range.
  - `noUselessStringRaw`: the patterns of a list all use `String.raw`, also those that need no escape.
  - `noDescendingSpecificity`: it compares selectors that never match the same element.
  - `useIterableCallbackReturn` skips `forEach`, whose callbacks here are often one short call.
- **`check-vscode`:** the settings and editor defaults in `editors/vscode/package.json` must match the tables in `editors/vscode/README.md`. The tests use a stand-in for the VS Code API, so they do not show how the extension behaves in a running editor.
- **`vsix`:** a new kind of `contributes` file needs a line in `cmd/vsixcheck` and in `tools/release/vsix.sh`.
- **`check-pygments` and `pygments-wheel`:** the package's version stays the placeholder `0.0.0`; the release stamps the tag. Types are checked with mypy, pinned in `requirements-types.txt`, on Python 3.10 or later only: mypy does not run on 3.9, so CI's run on the newest Python is the one that checks them. For a newer Python, add its hashes there. A new module needs a line in `modules` in `cmd/wheelcheck/main.go`. When a newer stable Python comes out, change the version in both workflows, in the condition of the upload step too.
- **`check-site`** checks the types first: plain JavaScript with types in JSDoc comments. What ships is `strict`, the tests are not. `site/README.md` says where a new page type, build step or test goes.
- **`notepadpp-zip`:** to ship another file, put it in `editors/notepadpp/` and add it to `shipped` in `cmd/notepadpack/main.go`. Colours and folding in a running Notepad++ are checked by hand, with `editors/notepadpp/CHECKLIST.txt`.

## CI and releases

Branch runs cover Linux and Windows amd64. `make tag-ready` adds both ARM platforms, for the acceptance of both tools; the VS Code extension is checked on amd64 only.

The release run repeats every check on the tagged commit, except `check-lint` and `check-site`, and a failure stops the release. Its archive check also compares each `pcm-lint` and `pcm-fmt` in the `.vsix` with the program that passed acceptance, byte for byte but for Go's build ID. `docs/agents/release.md` has the steps.

## Ratchet ledger

What is still loose. **Green** means observed on a real run: CI, a release run, or a local gate. A path that is wired but has never completed a real run goes here as *wired, unexercised*. Remove the entry once you have observed the run, and cite the run id in the commit message.

- **ratchet in the release run:** `fetch-depth: 0` in the `verify` job of `release.yml` is *wired, unexercised* (route: the next release run).
- **Types in the site's tests:** checked, but not `strict` (route: `strict` in `site/test/tsconfig.json`, about 250 errors, mostly elements that might be missing).
- **Pages still to be rewritten:** the pages in `tools/ratchet/pages-to-do.txt` are not held to the evidence rules, and the function files there may be incomplete and hold `old_notes` and `old_citation` (route: the file and `internal/todo` go once it is empty).
- **That list can grow until it is on `master`:** `ratchet` refuses a page that a commit of the branch took off, in a merge too, and, once `origin/master` has the list, every new entry. Until then a new entry passes, so that a page can move or be added. Review one by eye.
- **Run dates and build numbers:** found by their form. A month without a day, a date in a script and a build number of another CALYPSO release without the word "build" pass (route: review).
- **Parts of a function file:** only `## Example` and `## Behavior` may stand below the block. `## Common mistake` and `## Notes` belong to the format too, but the generator refuses them until the docs site is ready for them (route: `functionFileParts` in `cmd/catalogen/site.go`).
- **Shell format:** not checked (route: `shfmt` in `tools/lint/`, once the user approves it).
- **Coverage of `cmd/` and `tools/highlight/`:** no floors. `cmd/pcm-lint` shows 0% because its tests run the built program (route: a floor for each other package, in `tools/ratchet/coverage-floors.txt`).
