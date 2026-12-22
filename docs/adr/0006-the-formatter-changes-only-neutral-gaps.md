# The formatter changes only neutral gaps

`pcm-fmt` changes whitespace only at a **neutral gap**: a place on an explicit
list where evidence says whitespace carries no meaning. Every other gap stays
byte-identical. Each run checks, before it writes anything, that the output has
the same tokens as the input and differs from it only at listed gaps.

The usual formatter guarantee, that the output lexes to the same tokens, is not
enough for PCM. **Observed in CALYPSO:** `case a + 1` did not match and warned
that the case was used incorrectly, and `(1>0)and(2>0)` gave `9999` after a
missing-bracket warning (checked on CALYPSO 2021, build 7.2.20, 2026-12-17). A
formatter that spaced or closed up every operator would keep the tokens and
could still change what a script does.

## Considered Options

- **Token identity alone.** Rejected for the reason above.
- **Repair harmful spacing too**, such as `)and(` to `) and (`. Rejected. It
  changes what the script does, and reporting such lines is the linter's job.

## Consequences

- Some lines keep uneven spacing on purpose, such as the inside of a `case`
  line and the gap beside a sign or `not`.
- A new normalization needs evidence that its gap is neutral, not only a style
  preference.
