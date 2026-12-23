# The formatter changes only neutral gaps

`pcm-fmt` changes whitespace only at a **neutral gap**: a place on an explicit
list where evidence says whitespace carries no meaning. Every other gap stays
byte-identical. Each run checks, before it writes anything, that the output
differs from the input only at listed gaps, that every statement keeps its kind,
and that every part of a statement keeps its tokens.

The tokens are compared part by part: a target, a value, a condition, or one
field of a `for` header. Whole lines would not do. `x=-12` holds `=-` as one
token until the assignment is split off, and `5( 3 )` keeps its tokens as
`5(3)` but becomes a jump label.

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
  If they are ever repaired automatically, the linter does that too.

## Consequences

- Some lines keep uneven spacing on purpose, such as the inside of a `case`
  line and the gap beside a sign or `not`.
- A new normalization needs evidence that its gap is neutral, not only a style
  preference.
