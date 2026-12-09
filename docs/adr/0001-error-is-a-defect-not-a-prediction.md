# `error` states a defect in the text, not a prediction of failure

`pcm-lint` reports `error` when a line or block cannot be what the author meant
against a rule the guide states — a block with no terminator, a name that cannot
be a parameter, an index that is text. It does not claim the line will fail when
CALYPSO runs it. A message states a runtime consequence only where the manual or
a stated CALYPSO build supports it; otherwise it states the defect and what to
change.

Two consequences follow. The guide's one-line definition of `error`
(docs/lint.md, "How to read a finding") has to match this, because it
currently promises a runtime prediction the tool cannot always make. And a
finding kind is decided by what the finding asserts, never by how confident
it feels: opt-in checks stay opt-in because of noise, not because they are
less true.

## Considered Options

- **`error` as a runtime-failure prediction.** Rejected. Some defects have no
  documented runtime outcome at all — an unbalanced parenthesis is the shipped
  example — so this reading would demote the checks the tool exists to provide,
  including the missing-terminator check.
- **A severity ladder** (fatal / correctness / design / style). Rejected as a
  model for this tool: a PCM script is a flat sequence of statements with no
  functions or classes, so the design tier has no referent, and ruling classes
  apart by severity is what makes a tool easy to ignore.

## Consequences

- A rule whose defect claim cannot be stated with manual or build support ships
  as a `warning` until it can be. No rule may restate another rule's evidence;
  the guide is the single home for it, and decision records cite the section.
- A message that describes a runtime outcome is a promise, so changing one
  requires evidence, not just a rewording.
