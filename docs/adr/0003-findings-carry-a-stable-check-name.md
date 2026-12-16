# Findings carry a stable check name

Every finding `pcm-lint` prints (`error`, `warning`, `advisory`) ends with the
name of the check that produced it: `path:line: kind: message [check-name]`.
There is one name per check section of the guide (docs/lint.md). Each name is
chosen by hand and is part of the 1.0 output contract. The name is how a user
gets from a finding to its explanation, which is why `--help` lists flags only
and the guide is the single home for what each check means. It is also the key
that any later per-check switch or suppression would use.

A name holds neither the finding's kind nor its tier (default or
`--extra-warnings`). A check keeps its name when its heading is reworded, its
severity changes, or it moves between tiers. Notes and input failures (an
unreadable file) are not findings and carry no name. The code keeps the names in
one table, and `make check-docs` fails unless that table and the guide's name
lines match one-to-one.

## Considered Options

- **Names derived from the guide heading's anchor.** Rejected. Anchors are
  ugly (`for`/`next` becomes `fornext`), they include the kind, and they change
  whenever a heading is reworded, so a heading edit would break the frozen
  output.
- **One name per message shape.** Rejected for 1.0. Several guide sections
  (case structure, the first-`=` split) cover more than one shape, and the name
  exists to find the explanation, so it follows the guide's sections. A section
  can be split later as a deliberate, versioned change.
- **No name; the check list in `--help`.** Rejected. The list drifted: rule
  after rule shipped without its line. It also gave a finding no key back to
  its check, and it left 1.0 nothing to freeze for "finding names".

## Consequences

- Adding a check means adding its name to the table and a name line to its
  guide section. The gate makes sure neither step is skipped.
- Introducing names changes every finding line once, as a reviewed
  acceptance-manifest and corpus delta. After 1.0, renaming or removing a name
  is a breaking change.
- The name sits at the end of the line, so tools that split on `path:line:
  kind:` keep working.
