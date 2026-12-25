# Release runbook

How to publish a `pcm-lint` release. The tag-driven pipeline (`.github/workflows/release.yml`) builds `pcm-lint` for four platforms, runs the tests and the CLI acceptance suite on a real runner of each, and drafts the GitHub release with an archive per platform and `SHA256SUMS.txt`:

| Platform | Archive |
| --- | --- |
| Windows amd64 | `pcm-lint-windows-amd64.zip` |
| Windows arm64 | `pcm-lint-windows-arm64.zip` |
| Linux amd64 | `pcm-lint-linux-amd64.tar.gz` |
| Linux arm64 | `pcm-lint-linux-arm64.tar.gz` |

The platforms, their runners and the build flags come from `tools/release/`, shared with CI. `cmd/releasepack` writes the archives.

## Preconditions

1. `make verify` green. It includes the acceptance suite (`release-smoke`) and runs every example pair in `docs/lint.md` against the build (`check-docs`), so the guide's examples need no hand run. `check-docs` also runs both tools over the published examples in `examples/` and `docs/reference/`.
2. Every merge since the last release went through a green `make premerge`, and `master` is pushed. Origin runs no CI on `master`; the release run is the tagged commit's own test.
3. `make tag-ready` green on `master`. It refuses unless `master` is clean and equal to `origin/master`, fast-forwards the mirror's `master`, dispatches `ci.yml` there on `master` (the workflow's push trigger ignores `master`), and waits for the run to pass on all four platforms: Windows and Linux, each amd64 and arm64. A run uses billed minutes on the private mirror, so start it only when you mean to tag. It prints the run id and SHA for the release record and the `git tag -a` command for that SHA. It never tags or pushes a tag.

## Tag and push

1. Tag `master` with an annotated tag matching the prior pattern:
   `git tag -a vX.Y.Z -m "tag pcm-lint vX.Y.Z" master`
2. Push `master` first, then the tag: `git push origin master && git push origin vX.Y.Z`.
3. The pre-push guard allows `refs/tags/v*` but **blocks tag deletion**. To re-point a tag (e.g. the release run failed and the fix is now on `master`): `git tag -d vX.Y.Z && git tag -a vX.Y.Z -m "tag pcm-lint vX.Y.Z" master && git push --force origin vX.Y.Z`. A force-update matches the guard's `v*` carve-out; only re-point before any release has been published from that tag. If the failed run already created a draft, delete it first (`gh release delete vX.Y.Z`, without `--cleanup-tag`), or the re-run cannot create the release.

## Watch the run

1. `gh run watch <run-id>`; the run builds each platform's program, runs acceptance on it on a real runner, and creates a **draft** release from those same files. `make verify` and all four platforms must pass before `publish` runs. When one platform fails, GitHub cancels the others, so a run may show only the first fault.
2. When green, confirm the draft carries the four archives and `SHA256SUMS.txt` (`gh release view vX.Y.Z --json assets`).
3. `--generate-notes` produces only the changelog link; edit the body to add a one-paragraph summary of what the release adds (`gh release edit vX.Y.Z --notes "..."`), keeping the changelog line.
4. Publish the draft: `gh release edit vX.Y.Z --draft=false`. Nothing is public until this step.

## After publish

1. Write the release record (`release-verification.md` in the owning effort's Git-ignored `.scratch/` directory): artifact hashes (CI-built), platform acceptance results from the CI runners, the release URL, and a local tie-in run. Claim **CI-based verification only** unless the destination explicitly adds guest verification; never carry forward a prior release's clean-guest claims.
2. Refresh local artifacts so exactly one canonical place holds the current released binaries: download the release assets, extract the binaries into the owning effort's `release/<target>/` dirs alongside `SHA256SUMS.txt`, and re-run the acceptance suite against the downloaded binary with `--expect-version vX.Y.Z`, which also confirms the tag was stamped.
3. Add a one-line superseded pointer to the *previous* release's record rather than rewriting it.
4. Update repo docs that name the current release location (README's Download section: once a release carries all four archives, drop its note that earlier ones have two). For each ledger entry marked *wired, unexercised*, decide whether this run exercised it, and if so raise it to green, citing the run id.
