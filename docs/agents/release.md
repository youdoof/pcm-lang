# Release runbook

How to publish a release of `pcm-lint`, `pcm-fmt`, the VS Code extension, the Notepad++ files and the Pygments lexer. All ship under one tag and version number (`docs/adr/0008-every-surface-shares-one-version.md`). The tag-driven pipeline (`.github/workflows/release.yml`) builds both tools for four platforms, runs the tests and each tool's CLI acceptance suite on a real runner of each. It also checks the VS Code extension on Linux and Windows and packages it, and checks the lexer and builds its wheel on the oldest and the newest Python. Then it drafts the GitHub release with eleven downloads and `SHA256SUMS.txt`: `pcm-lang-X.Y.Z.vsix`, `pcm-lang-notepadpp-X.Y.Z.zip`, `pygments_pcm-X.Y.Z-py3-none-any.whl`, and one archive per tool and platform:

| Platform | `pcm-lint` | `pcm-fmt` |
| --- | --- | --- |
| Windows amd64 | `pcm-lint-windows-amd64.zip` | `pcm-fmt-windows-amd64.zip` |
| Windows arm64 | `pcm-lint-windows-arm64.zip` | `pcm-fmt-windows-arm64.zip` |
| Linux amd64 | `pcm-lint-linux-amd64.tar.gz` | `pcm-fmt-linux-amd64.tar.gz` |
| Linux arm64 | `pcm-lint-linux-arm64.tar.gz` | `pcm-fmt-linux-arm64.tar.gz` |

The platforms, their runners and the build flags come from `tools/release/`, shared with CI. `cmd/releasepack` writes the archives of the tools and the checksums; `cmd/notepadpack` writes the Notepad++ zip, `tools/release/pygments-wheel.sh` the wheel, and `tools/release/vsix.sh` the `.vsix`. Nothing is uploaded to PyPI or an extension store. The docs site is not part of a release: it has no version, and every push to `master` deploys it.

## Preconditions

1. `make verify` green. It includes the acceptance suites of both tools (`release-smoke`) and runs every example in `docs/lint.md` and `docs/fmt.md` against the build (`check-docs`), so the guides' examples need no hand run. `check-docs` also runs both tools over the published examples in `examples/` and `docs/reference/`.
2. Every merge since the last release went through a green `make premerge`, and `master` is pushed. On `master`, origin runs only `deploy-site.yml`, which puts the docs site online and tests nothing; the release run is the tagged commit's own test.
3. `make tag-ready` green on `master`. It refuses unless `master` is clean and equal to `origin/master`, fast-forwards the mirror's `master`, dispatches `ci.yml` there on `master` (the workflow's push trigger ignores `master`), and waits for the run to pass on all four platforms: Windows and Linux, each amd64 and arm64. A run uses billed minutes on the private mirror, so start it only when you mean to tag. It prints the run id and SHA for the release record and the `git tag -a` command for that SHA. It never tags or pushes a tag.
4. If the colours or folding in Notepad++ changed since the last release, the user has run `editors/notepadpp/CHECKLIST.txt` on Windows, and `INSTALL.txt` names the Notepad++ version they used. Changes to word lists alone do not need it.
5. If the VS Code extension's behaviour changed since the last release, the user has tried a package from `make vsix` in VS Code on Windows. Changes to word lists alone do not need it.
6. In `editors/vscode/CHANGELOG.md`, the heading `Unreleased` is now the version and date of the release. If nothing changed in the extension, the new heading says so.

## Tag and push

1. Tag `master` with an annotated tag (up to v1.0.1 the message said `pcm-lint`):
   `git tag -a vX.Y.Z -m "tag pcm-lang vX.Y.Z" master`
2. Push `master` first, which also deploys the docs site, then the tag: `git push origin master && git push origin vX.Y.Z`.
3. The pre-push guard allows `refs/tags/v*` but **blocks tag deletion**. To re-point a tag (e.g. the release run failed and the fix is now on `master`): `git tag -d vX.Y.Z && git tag -a vX.Y.Z -m "tag pcm-lang vX.Y.Z" master && git push --force origin vX.Y.Z`. A force-update matches the guard's `v*` carve-out; only re-point before any release has been published from that tag. If the failed run already created a draft, delete it first (`gh release delete vX.Y.Z`, without `--cleanup-tag`), or the re-run cannot create the release.

## Watch the run

1. `gh run watch <run-id>`; the run builds both programs of each platform, runs each one's acceptance suite on a real runner, and creates a **draft** release from those same files. `make verify`, all four platforms, both systems of the extension's check and both Python versions of the lexer's check must pass before `publish` runs. When one platform or Python version fails, GitHub cancels the others of its kind, so a run may show only the first fault.
2. When green, confirm the draft carries the eleven downloads and `SHA256SUMS.txt` (`gh release view vX.Y.Z --json assets`).
3. `--generate-notes` produces only the changelog link; edit the body to add a summary of what the release changes (`gh release edit vX.Y.Z --notes-file FILE`), keeping the changelog line. Cover both tools, the VS Code extension, the Notepad++ files and the Pygments lexer, and say what did not change. Name each change of the formatting style, and new `pcm-lint` errors that can turn an exit status of `0` into `1`, and any change to the extension, the Notepad++ files or the lexer that breaks an installed setup. Run the public-surface check on the file first.
4. Publish the draft: `gh release edit vX.Y.Z --draft=false`. Nothing is public until this step.

## After publish

1. Write the release record (`release-verification.md` in the owning effort's Git-ignored `.scratch/` directory): artifact hashes (CI-built), platform acceptance results from the CI runners, the release URL, and a local tie-in run. Claim **CI-based verification only** unless the destination explicitly adds guest verification; never carry forward a prior release's clean-guest claims.
2. Refresh local artifacts so exactly one canonical place holds the current released binaries: download the release assets, extract the binaries of both tools into the owning effort's `release/<target>/` dirs alongside `SHA256SUMS.txt`, the Notepad++ zip, the wheel and the `.vsix`, and re-run each tool's acceptance suite against its downloaded binary with `--expect-version vX.Y.Z`, which also confirms the tag was stamped (`pcm-fmt` needs `--manifest tools/acceptance-fmt/manifest.json`).
3. Add a one-line superseded pointer to the *previous* release's record rather than rewriting it.
4. Update repo docs that name the current release location ([`docs/install.md`](../install.md) names the archives of the latest release and shows its version). For each entry marked *wired, unexercised* in the ledger in [`gates.md`](gates.md#ratchet-ledger), decide whether this run exercised it, and if so remove it, citing the run id in the commit message.
