# Replace line-scan checks with a parse-then-rule-evaluation pipeline

The linter's original design ("no PCM parser": independent shape checks over preprocessed lines, plus a hand-rolled document scan per context-hungry check) cannot see whole classes of defects and re-implements cross-line logic in every check that needs it. We are replacing it with a three-stage pipeline: a lexer and parser build a syntax tree of the **PCM script** (new package `internal/syntax`), rules evaluate over that tree plus one shared document-level flow pass, and a reporting stage formats findings. Migration is strangler-style: existing checks and gates stay green while rule groups port one at a time; CLI output (messages, kinds, exit codes) stays byte-identical to the acceptance manifest until a deliberate flip, at which point the "no PCM parser" statement in `docs/lint.md` and `README.md` is updated. A **Quirk** — behavior where the installed implementation deviates from what a script author would expect — is reported as a finding with a per-quirk severity decided when the **Grammar document** (`docs/grammar.md`) is written, never silently tolerated; this follows ADR 0001's error-is-a-defect principle.

## Considered Options

- **Keep the no-parser line-scan design**: rejected. Its structural costs are inventoried: the whole-file advisory skip on any `goto` line, `selectCase` advisory stops, false positives such as `//` inside a string literal being reported as an unterminated string, and silence on goto labels, case lines, builtin calls, and condition validity (`if foo = 0 then` uses an assignment shape where equality requires `==` and nothing speaks).
- **Big-bang rewrite**: rejected. The byte-pinned acceptance suite and the coverage floor make incremental porting verifiable; a rewrite trades that for weeks of red gates with no new findings to show.

## Consequences

- Stage 1 lands in `internal/syntax` before any `internal/lint` change; `cmd/pcm-lint` is untouched until the flip.
- The **Grammar document** is the parser's contract and precedes parser code.
- Parse coverage (cleanly parsed vs. degraded statements over a real corpus) is the stage-1 quality metric, established by a spike before the migration is committed.
- The public claim "no PCM parser" lives on until the flip; changing it is part of the flip, not a side effect.
