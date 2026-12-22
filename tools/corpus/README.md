# Committed lint-only corpus

Lint-only fragments that pin what `pcm-lint` reports on the shapes the guide
and the grammar document describe. Each fragment is a small, deliberately
crafted PCM-looking snippet with the findings it must produce written into the
file. `make corpus` runs the built `pcm-lint` over every fragment and fails on
either side of the contract: an **unexpected finding** the fragment did not
predict, or a **missing expected finding** it did.

This is not the acceptance suite. `tools/acceptance/` pins the public CLI
contract (arguments, streams, exit status, line numbers); the table tests under
`cmd/pcm-lint/` and `internal/lint/` pin the check logic. The corpus pins the
per-quirk shapes end to end, one fragment per behavior the guide documents, so a
rule change that alters output fails a small, named file instead of the
acceptance manifest or a table row.

## Layout

```
tools/corpus/
├── <area>/<slug>.pcm     one fragment per behavior or anti-example
└── smoke/smoke.pcm       harness self-check: keeps both directions honest
```

Areas follow a script's lifecycle, from line classification to builtin
calls: `classification/`, `statements/`, `expressions/`, `control-flow/`,
`catalog/`. A formatting decision gets its own area directory
when one lands. `smoke/` is reserved for the harness self-check; it is not a
rule area.

Harvested real-world scripts never enter this tree. Real scripts are evidence
only and stay machine-local under `.scratch/corpus/`; a fragment here is
synthetic, derived from a behavior rather than copied from a plan.

## Fragment format

A fragment ends its lines in CR LF, the only line end CALYPSO reads:
`.gitattributes` checks every fragment out that way. A fragment that pins a
line-end shape is listed there as byte-exact (`-text`) and keeps its bytes.

The first line must be exactly:

```
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
```

That header is what tells an operator the snippet must never be executed, and
it is the same wording the guide uses for its examples.

Every fragment declares its expectations. Annotations are PCM comments, count
as physical lines like any other comment, and must start at column 1:

```
// expect: <line>: <kind>: <exact message> [<check-name>]
// expect: none
// flags: --extra-warnings --external-params
```

- `<line>` is the physical line number the finding reports.
- `<kind>` is `error`, `warning`, or `advisory`.
- `<message>` must match the finding text exactly, ending with the finding's
  check name in square brackets, as `pcm-lint` prints it. A deliberate wording
  change updates the fragment in the same change that updates the guide and
  the acceptance manifest.
- `// expect: none` pins a fragment that must stay silent. Every fragment needs
  either at least one `expect` line or the explicit `none`; a missing
  annotation is a harness error, not silence by default.
- `// flags:` runs this one fragment with optional analyses. Allowed values are
  `-e` / `--external-params` and `-x` / `--extra-warnings`. Default-silent
  extra checks need a pair of fragments: one that stays silent without the flag
  (when that is the contract) and one with `// flags: -x` that fires.
- `-v` / `--verbose` is not allowed: coverage notes are not findings, so the
  checker cannot pin them as expectations.

A fragment with an expected `error` makes `pcm-lint` exit `1`; one with only
warnings, advisories, or `none` exits `0`. The checker enforces that coupling.

Example:

```
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
for bin = 1 to 3
next

// expect: 3: error: A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next. [malformed-next]
```

## Run it

```sh
make corpus                 # builds pcm-lint into a temp dir and checks tools/corpus/
go run ./cmd/corpuscheck --exe ./pcm-lint tools/corpus
go run ./cmd/corpuscheck --exe ./pcm-lint tools/corpus/statements
```

`make corpus` is chained into `make verify`, so the corpus is part of every
local and CI gate run. It reports one `PASS <fragment>` line per file and
`FAILED <n> corpus fragments.` on the first failing run, with each problem
under the fragment it belongs to.

## What a failure means

- **unexpected finding** — the fragment produced a finding it does not predict.
  Either the rule widened, or the fragment needs a deliberate expectation.
- **missing expected finding** — the finding the fragment pins stopped firing.
  Do not delete the expectation to make the gate pass; decide which side is
  wrong.
- **format errors** — a missing header, an unparseable or misplaced
  annotation, an unknown flag, a wrong exit status, or anything on stderr.
  These are harness problems: fix the fragment before judging the rule.

The smoke fragment proves the passing direction on every run. The two failing
directions are pinned by `cmd/corpuscheck/main_test.go`
(`TestDiffUnexpectedFinding`, `TestDiffMissingExpectedFinding`), so the harness
cannot quietly degrade into always-pass.
