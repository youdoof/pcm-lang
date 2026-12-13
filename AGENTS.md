## Agent skills

### Issue tracker

Maintainers track issues and specs as local Markdown files under `.scratch/`. See `docs/agents/issue-tracker.md`. That directory is Git-ignored, absent from a fresh clone, and hidden from glob-style searches; list it with `ls` when present.

### Triage labels

Use the standard labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, and `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

This is a single-context repo; read the root `GLOSSARY.md`, and any decision records in `docs/adr/` if that directory exists. See `docs/agents/domain.md`.

### Gates and verify

`make verify` is the single entry point — run it before declaring any change done. It chains, in order:

1. `check-fmt` — fails if `gofmt -l .` lists any file (run `gofmt -w` to fix)
2. `check-docs` — `go run ./cmd/docscheck docs/lint.md`; each rule section must name a finding kind (`error`/`warning`) and carry exactly one evidence label, or the unverified clause
3. `vet` — `go vet ./...`
4. `build` — `go build ./...`
5. `test` — `go test -count=1 ./...`
6. `cover` — statement-coverage floor for `internal/lint` (99.2%)
7. `corpus` — `go run ./cmd/corpuscheck` over `tools/corpus/`; the built binary must produce exactly the findings each lint-only fragment pins, with no unexpected or missing finding

`make release-smoke` builds a host-native binary and runs the 108-case CLI acceptance suite in `tools/acceptance/` against it. CI additionally runs that suite on Ubuntu and Windows; `release.yml` runs it per release target before publishing.

`make corpus-real` is a local-only, non-gating drift report: it diffs the Git-ignored real-world corpus under `.scratch/corpus/` against its manifest and reports unexpected or missing findings, a changed exit status, and `.para` files the manifest does not name. It is deliberately absent from `make verify`; harvested scripts are evidence, never fixtures.

All Go tooling is standard; no gate needs a new dependency. CI (`.github/workflows/ci.yml`) runs `make verify` on every push to master and every PR; `release.yml` runs tests on tag pushes.

Tagging a release is its own gate: a `v*` tag may only be pushed when the latest `master` CI run is green **on the commit the tag points at** — the machine-local pre-push guard enforces this mechanically. Push `master`, let CI finish, then tag; the full procedure is [the release runbook](docs/agents/release.md).

### Hook inventory

`core.hooksPath` is set to `.githooks/` (repo-local; if unset after a fresh clone, run `git config core.hooksPath .githooks`).

- `.githooks/pre-commit` — delegates to an optional machine-local public-surface check (an unpublished local script; skipped when not installed), then runs `check-fmt vet test`.
- `.githooks/pre-push` — delegates to the same optional check: only `master` and `v*` release tags to origin, the tag additionally gated on a green CI run for the tagged commit (see "Gates and verify"); tag deletion stays blocked.

### Ratchet ledger

Claims of **green** mean observed on a real run — a CI run, a release run, or a local gate. A path that is wired but has never completed a real run is recorded as *wired, unexercised*, never as green; raise it to green only after observing it.

- format: enforced via `check-fmt`, green
- vet: green, 0 violations
- tests: suites live in `cmd/pcm-lint` (CLI fixtures, the contract layer) and `internal/lint` (in-package table tests, 120 functions / 762 cases, observed 2026-12-10). Coverage is gated: `make verify` runs the `cover` target, a 99.2% statement floor for `internal/lint` (raised from 97.7% at the deliberate flip and to 99.2% with the flip's review fixes, 2026-12-10; suite at 99.2%, re-observed after the shared expression walker, the quirk-4 activation, and the quirk-37 value-slot rule) — raise the floor as coverage grows, never lower it to make a change pass. The single-`=` condition check landed 2026-12-09 (the maintainer-observed mis-lint `if foo = 0 then`): a lone `=` with an operand before it inside an `if`/`until` condition is an error; a condition whose first token is the lone `=` stays silent because the malformed-header checks own that shape. Known gaps (`for total` never-runs; a bare `next` at top level; `assignsIndex` label exemption) are recorded in maintainer-local notes and are follow-up candidates, not defects to fix silently. Two further debts from the lint-rewrite review, also follow-up candidates: the text slots (if and until conditions, for headers, case match lists, goto destinations) still keep the masked-scan paths that serve the string-index and grouping/expression-shape checks, so those checks read those slots as text until the slot wiring lands; and the two casing stances — quirk 17 naming closers against the case-folded tree while the terminator and malformed-header checks keep their exact-case gates — await deliberate unification. The 2026-12-08 coupon run answered the never-runs premise at runtime — a reversed-range body skip is harmless and non-contaminating, and body assignments persist past `next` when the body ran — and those answers live in docs/lint.md; the `for total` header-split skip stays the open question. The no-space closer prefixes gap closed on 2026-12-08: a `next`-prefixed closer with a bare or non-identifier tail is now reported when it would close an open for block, and the top-level glued prefix's silence is evidence-backed; the top-level bare `next` stays a known gap until probed. The indexed-base reads gap closed on 2026-12-08: indexed writes register their full literal-index name, a literal-index read with no matching write raises the read-before-assign advisory naming the indexed text as written, and a read with an expression index records the per-stop note while coverage continues past it; the per-stop note is suppressed on a line where the string-literal-as-index error already fires — the error names the broken access and its fix, so the note would restate it (pinned by a contract fixture and an acceptance case, 2026-12-08)
- CI: green — verify plus the acceptance suite observed on ubuntu-latest and windows-latest (run 48696942983, 2026-12-11)
- corpus: green — observed in CI on ubuntu-latest (run 49057691903, 2026-12-13) — `make corpus` builds `pcm-lint` and checks the committed lint-only fragments under `tools/corpus/` (the smoke fragment plus one per rule as each lands), failing on an unexpected finding or a missing expected finding; the two failure directions are pinned by `cmd/corpuscheck/main_test.go`. Wired into `make verify`; observed on 2026-12-11 with the smoke fragment, and both failure directions observed by mutating a copy
- acceptance: 108-case CLI suite (`tools/acceptance/`) green, wired into `make release-smoke`, `ci.yml` (ubuntu + windows), and `release.yml` (per target); observed green on ubuntu-latest and windows-latest, 2026-12-11 — the first Windows run caught the help-text case templating its literal slashes as `{p}` path separators, fixed and pinned the same day; the manifest pins exact CLI output, so any CLI change fails it until the manifest is updated deliberately. Quirk 37 landed 2026-12-10: the parser records a statement's value-slot verdict (`ValueFailed`) and the quirk walk reports an unparseable or empty slot as an error, so the previously silent broken-value shapes — including the prose lines the old non-PCM acceptance case pinned quiet — now report; the target-index slot's parse failure stays a recorded limitation
  - verbose coverage: green — observed in CI on ubuntu-latest and windows-latest, 2026-12-11

### Conventions the gates cannot catch

- Evidence labels per `docs/reference/README.md` — content judgment, not checkable mechanically; that doc is the single source of truth for the label names.
- The public-surface check catches its pattern list only; material kept in the Git-ignored `sources/` and `.scratch/` directories must never be pasted verbatim. A public surface is this repository's GitHub remote, its issues and pull requests, or any document shared outside the machine it was written on.
