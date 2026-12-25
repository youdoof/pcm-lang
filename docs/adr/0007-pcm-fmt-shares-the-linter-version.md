# pcm-fmt shares the linter's version number

`pcm-fmt` is released under the same `v*` tag and version number as `pcm-lint`,
in archives of its own. Its first release is therefore a 1.x minor release of
the project, not a 0.x, and its compatibility promise holds from that release.

Both tools read scripts through the same parser, so one tag means a parser fix
reaches both together, and there is one release workflow to trust.

## Considered Options

- **A tag series of its own**, such as `pcm-fmt-v0.1.0`. Rejected. It would let
  the formatter start at 0.x, but it needs a second release workflow and
  runbook, and GitHub's "latest release" link, which the README uses, could
  point at a release without the linter.
- **A preview label on the first releases.** Rejected. A tool that rewrites
  files has to be trustworthy from its first release. A minor release may
  change the formatting style, so the promise fixes only a small command line.

## Consequences

- A release may change only one of the two tools.
- Breaking either tool's fixed surface means a new major version for both.
- An unfinished formatter does not hold up linter releases. It was on `master`
  but not in the release workflow until its neutral gaps had been checked on an
  installed CALYPSO 2021 build (2026-12-23). v1.1.0 is planned as its first
  release.
