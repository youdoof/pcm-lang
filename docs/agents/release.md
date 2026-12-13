# Release runbook

How to publish a `pcm-lint` release. The tag-driven pipeline (`.github/workflows/release.yml`) builds both targets, runs the tests and the CLI acceptance suite on real OS runners, and publishes the GitHub release with `SHA256SUMS.txt`.

## Preconditions

1. `make verify` green. It includes the acceptance suite (`release-smoke`).
2. `master` pushed and its CI run green **on the commit to be tagged**. The machine-local pre-push guard refuses a `v*` tag otherwise; run `gh run list --branch master --limit 1` to check. Never tag past a red or pending run — investigate it first.

## Tag and push

1. Tag `master` with an annotated tag matching the prior pattern:
   `git tag -a vX.Y.Z -m "tag pcm-lint vX.Y.Z" master`
2. Push `master` first, then the tag: `git push origin master && git push origin vX.Y.Z`.
3. The pre-push guard allows `refs/tags/v*` but **blocks tag deletion**. To re-point a tag (e.g. the release run failed and the fix is now on `master`): `git tag -d vX.Y.Z && git tag -a vX.Y.Z -m "tag pcm-lint vX.Y.Z" master && git push --force origin vX.Y.Z`. A force-update matches the guard's `v*` carve-out; only re-point before any release has been published from that tag. If the failed run already created a draft, delete it first (`gh release delete vX.Y.Z`, without `--cleanup-tag`), or the re-run cannot create the release.

## Watch the run

1. `gh run watch <run-id>`; the run first checks that CI is green on the tagged commit, then builds each target, runs acceptance on real runners, and creates a **draft** release. Linux and Windows must both pass before `publish` runs.
2. When green, confirm the draft carries both archives and `SHA256SUMS.txt` (`gh release view vX.Y.Z --json assets`).
3. `--generate-notes` produces only the changelog link; edit the body to add a one-paragraph summary of what the release adds (`gh release edit vX.Y.Z --notes "..."`), keeping the changelog line.
4. Publish the draft: `gh release edit vX.Y.Z --draft=false`. Nothing is public until this step.

## After publish

1. Write the release record (`release-verification.md` in the owning effort's Git-ignored `.scratch/` directory): artifact hashes (CI-built), platform acceptance results from the CI runners, the release URL, and a local tie-in run. Claim **CI-based verification only** unless the destination explicitly adds guest verification; never carry forward a prior release's clean-guest claims.
2. Refresh local artifacts so exactly one canonical place holds the current released binaries: download the release assets, extract the binaries into the owning effort's `release/<target>/` dirs alongside `SHA256SUMS.txt`, and re-run the acceptance suite against the downloaded binary with `--expect-version vX.Y.Z`, which also confirms the tag was stamped.
3. Add a one-line superseded pointer to the *previous* release's record rather than rewriting it.
4. Update repo docs that name the current release location (README's build-and-test snippet) and the ratchet ledger if a gate's status changed.
