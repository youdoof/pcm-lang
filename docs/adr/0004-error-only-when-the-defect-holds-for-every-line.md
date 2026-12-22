# A check is an `error` only when its defect holds for every line it fires on

This refines [ADR 0001](0001-error-is-a-defect-not-a-prediction.md). A check
reports `error` only when every line it fires on cannot be what the author
meant. The evidence must show one of three outcomes: no value, `9999` or a
garbled value, or a change in which lines run. If any line the check fires on
can still run correctly, the check is a `warning`.

The evidence is Documented or Observed in CALYPSO, as the
[reference](../reference/README.md) defines those labels. One Observed run
covers more shapes than the one it probed only where the guide shows those
shapes are evaluated the same way. An example is a `not` before
`>` and the same `not` before `+`: in both, the operator works on a truth value
(docs/lint.md, "`not` before an ordering comparison or arithmetic"). Where the
guide shows no such link, each shape stands on its own evidence.

A check whose lines split, some broken and some sometimes correct, becomes two
checks before 1.0. Each gets its own guide section and its own check name
([ADR 0003](0003-findings-carry-a-stable-check-name.md)), so one name never
carries two kinds. The first split is `not-before-comparison`. A `not` before
`==` or `<>` stays a warning under that name, since `(not a) == b` is a valid
test when both sides hold truth values. A `not` before an ordering comparison
or arithmetic is the new error `not-before-operator`.

## Considered Options

- **An error when the most common line is broken.** Rejected. A user who
  wrote the correct shape would get an error and a non-zero exit status, and
  exit status `1` is a promise that something in the file is broken.
- **One check with a kind per shape.** Rejected. ADR 0003 makes the name the
  key to one guide section and, later, to a per-check switch, so a name that
  prints both kinds could not be switched or explained as one thing.
- **Extend one probe to every shape the check covers.** Rejected. A probe
  speaks for shapes the guide shows are evaluated the same way, and for no
  others; the remaining shapes keep their own label until a run covers them.

## Consequences

- Raising a warning to an error needs evidence for every shape it fires on.
  The guide section names the run and the link that carries it to the other
  shapes, and states plainly what stays unverified.
- A split is a deliberate output change: a new name in the check table, a new
  guide section, and a reviewed acceptance delta. After 1.0 it is a minor
  change when the old name survives on one part
  ([ADR 0005](0005-a-minor-release-may-add-errors.md)). Removing or renaming a
  name stays a breaking change (ADR 0003).
- ADR 0001 still decides what an `error` asserts: a defect in the text, not a
  prediction. This record decides only when the evidence allows that kind.
