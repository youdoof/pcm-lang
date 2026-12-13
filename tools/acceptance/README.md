# pcm-lint CLI acceptance suite

109 cases that pin the public CLI contract of `pcm-lint`: stdout, stderr,
exit status, and physical line numbers. The suite covers every default check,
the extra-warning checks as default-silent / `-x`-firing pairs, the opt-in
external-parameter advisory with its loop semantics and per-stop notes, the
help text and version flag, every LF/CRLF × BOM × final-newline combination, batch ordering,
argument handling, and input-failure continuation. Case names follow the
guest-verification logs kept from the original release testing (maintainer-local,
not published).

- `manifest.json` — the cases: args, expected outputs, and per-OS overrides
  where the OS error text or path separator differs. `{run_dir}` and `{p}`
  are placeholders for the run directory and native path separator;
  `{version}` is the version the executable should report (`dev` unless the
  runner is told otherwise).
- `fixtures/` — the exact input bytes staged into a fresh run directory per
  case. `missing/` and `added/` hold the eight line-ending variants each and
  are staged flat when a case names them. `.gitattributes` keeps these bytes
  untouched by Git.
- `run_acceptance.py` — runner for POSIX guests and CI (python3, stdlib only).
- `run_acceptance.ps1` — runner for Windows guests (PowerShell 5.1+ and pwsh 7;
  no modules beyond the OS). Development happens on Linux, so this runner is
  validated only by the Windows CI job — changes to it are unproven until a
  real Windows run completes.

## Run it

Against a host-native build (from the repo root):

```sh
make release-smoke          # builds into a temp dir, runs the Python runner
```

Against a specific executable, host or guest:

```sh
python3 tools/acceptance/run_acceptance.py --exe /path/to/pcm-lint
pwsh tools/acceptance/run_acceptance.ps1 -ExePath C:\path\to\pcm-lint.exe
```

A release executable reports its tag from `--version`; a local build reports
`dev`. Against a release executable, pass the tag it was built from:
`--expect-version v0.3.0` (Python) or `-ExpectVersion v0.3.0` (PowerShell).

For a clean-guest check, copy one release executable plus this `tools/acceptance/`
folder into a writable folder under a standard account and run the runner for
that guest's OS. The runner needs no toolchain, network, or admin rights; it
prints the executable's SHA-256 so the log can be tied to a release artifact.

CI runs this suite on `ubuntu-latest` and `windows-latest` on every push and
pull request (`.github/workflows/ci.yml`), and against the exact release
binaries before they are published (`.github/workflows/release.yml`).

Provenance: reconstructed from the original guest-verification logs; the
original one-off manifest was not preserved. The committed suite reproduces
the original 35 recorded PASS lines (modulo the run-directory path and the
OS-native error text); the expansion cases were authored from the per-check
catalog in [`docs/lint.md`](../../docs/lint.md), then confirmed against the
merged implementation.
