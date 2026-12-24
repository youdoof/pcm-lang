# pcm-lint CLI acceptance suite

Cases that pin the public CLI contract of `pcm-lint`: stdout, stderr,
exit status, and physical line numbers. The suite covers every default check
(`TestManifestCoversEveryCheck` in `cmd/acceptcheck` fails when a check has no case),
the extra-warning checks as default-silent / `-x`-firing pairs, the opt-in
external-parameter advisory with its loop semantics and per-stop notes, the
help text and version flag, every LF/CRLF × BOM × final-newline combination, batch ordering,
argument handling, standard input (`-`), and input-failure continuation. Case names follow the
guest-verification logs kept from the original release testing (maintainer-local,
not published).

- `manifest.json` — the cases: args, expected outputs, and per-OS overrides
  where the OS error text or path separator differs (macOS takes
  `expect_linux`). `{run_dir}` and `{p}`
  are placeholders for the run directory and native path separator;
  `{version}` is the version the executable should report (`dev` unless the
  runner is told otherwise), and `{guide_ref}` is the Git ref of the guide URL
  in the help text: that version, or `master` for `dev`.
- `fixtures/` — the exact input bytes staged into a fresh run directory per
  case. `missing/` and `added/` hold the eight line-ending variants each and
  are staged flat when a case names them. `.gitattributes` keeps these bytes
  untouched by Git. Every fixture ends its lines in CR LF, the only line end
  CALYPSO reads, except the four `lf-*` variants in each of `missing/` and
  `added/`, which keep LF line ends and so draw the bare-line-feed error.

The runner is [`cmd/acceptcheck`](../../cmd/acceptcheck), one Go program for
every OS. It replaced separate Python and PowerShell runners, so the suite has
one implementation to trust.

## Run it

Against a host-native build (from the repo root):

```sh
make release-smoke          # builds into a temp dir, runs cmd/acceptcheck
```

Against a specific executable:

```sh
go run ./cmd/acceptcheck --exe /path/to/pcm-lint
```

A release executable reports its tag from `--version`; a local build reports
`dev`, and `--help` links the guide at the same ref. Against a release executable, pass the tag it was built from:
`--expect-version v0.3.0`. The runner prints the executable's SHA-256 so the log
can be tied to a release artifact.

Releases are verified in CI only. A run on a machine without Go would need a
pre-built `acceptcheck` binary next to this folder (`go build ./cmd/acceptcheck`
for that OS), started from the repository root or with `--manifest`.

CI (`.github/workflows/ci.yml`, on the private CI mirror) runs this suite and
the `pcm-fmt` one on a real runner of each platform:

- `make premerge` covers Linux and Windows amd64, for every feature branch.
- `make tag-ready` covers six platforms, for the commit about to be tagged:
  Windows, Linux and macOS, each amd64 and arm64.

`tools/release/platforms.sh` lists the platforms and their runners. The release
workflow (`.github/workflows/release.yml`) runs this suite again, against the
exact release binaries, before they are published.

Provenance: reconstructed from the original guest-verification logs; the
original one-off manifest was not preserved. The committed suite reproduces
the original 35 recorded PASS lines (modulo the run-directory path and the
OS-native error text); the expansion cases were authored from the per-check
catalog in [`docs/lint.md`](../../docs/lint.md), then confirmed against the
merged implementation.
