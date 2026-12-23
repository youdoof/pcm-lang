# Every surface shares one version number

The Notepad++ files, the VS Code extension and the Pygments lexer are released
under the same `v*` tag and version number as `pcm-lint` and `pcm-fmt`. This
extends [ADR 0007](0007-pcm-fmt-shares-the-linter-version.md) from the two
command-line tools to everything the repository releases. The docs site has no
version: it is deployed from `master`.

One tag keeps one release workflow and one runbook, and GitHub's "latest
release" link always leads to every file.

## Considered Options

- **A tag series for the editor files**, such as `editors-v0.1.0`. Rejected. It
  would let them move at their own pace and start at 0.x, but it needs a second
  workflow, runbook and push-guard rule, and "latest release" could point at a
  release without the linter.

## Consequences

- A one-line snippet fix is a new version of everything, and a release may
  change only one surface.
- The compatibility promise still covers only `pcm-lint` and `pcm-fmt`. A change
  to an editor surface or the lexer never forces a major version; the release
  notes name one that would break a user's setup.
- An unfinished surface can be on `master`. Adding it to the release workflow is
  its last, separate change. From then on, its failing check stops the release.
