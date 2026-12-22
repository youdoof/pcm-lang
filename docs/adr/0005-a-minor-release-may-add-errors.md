# A minor release may add errors

After 1.0, a minor release of `pcm-lint` may add a check of any kind, including
a default `error`. A script that exited `0` can then exit `1` without having
changed. The frozen surface is the flags, the exit statuses, the finding line's
format and the check names, not the set of findings a script draws. The guide's
[Compatibility section](../lint.md#compatibility) is the only full statement of
the contract; this record holds the reasoning.

A new error does not make a working script broken. It reports a defect that was
already in the text ([ADR 0001](0001-error-is-a-defect-not-a-prediction.md)),
and finding more of those is what a new version of a linter is for. Someone who
needs identical results from run to run pins a version.

## Considered Options

- **A major release for anything that can newly cause exit status `1`.**
  Rejected. Nearly every useful rule would need one, so the major number would
  stop telling users that the surface their tools depend on had changed.
- **New checks start as warnings, or behind `--extra-warnings`.** Rejected. It
  mislabels a known defect.
  [ADR 0004](0004-error-only-when-the-defect-holds-for-every-line.md) sets the
  kind from the evidence, and the opt-in tier is for checks that can fire on
  correct scripts, not for recent ones.

## Consequences

- An automated check that runs the latest version can start failing after a
  minor release. The Compatibility section says so and tells users to pin.
- The same rule covers a severity change, a move between tiers, and a split
  whose old name survives on one part. All are minor changes.
- A patch release never adds a finding on purpose. A fix that makes an existing
  check fire on more lines waits for a minor release.
- Tools key on the check name, never on the message, whose wording can change in
  any release.
