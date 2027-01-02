## Agent skills

- **Issue tracker:** Local markdown in `.scratch/`, read and written with `pocket`. See `docs/agents/issue-tracker.md`.
- **Triage labels:** `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.
- **Domain docs:** single-context repo. Read `GLOSSARY.md` and `docs/adr/`. See `docs/agents/domain.md`.
- **Release:** before tagging or publishing, follow `docs/agents/release.md`.
- **Gates:** when a gate fails and its message doesn't say why, or before you change a gate, a CI workflow or a packaging script, read `docs/agents/gates.md`. It also lists what is still loose.
- **Pages:** before you write or edit a page of the Reference, a guide or the docs site, read `VOICE.md`, and `docs/reference/README.md` for the evidence labels. The runs behind a page go in its evidence file: `docs/evidence/README.md`.
- **Known debts:** before changing how `internal/lint` or `internal/syntax` reads a statement's text, read `docs/agents/known-debts.md`. Each debt gets its own ticket; leave it as it is in other work.

## Gates

Run `make verify` before calling any change done. It needs only Go and Bash. The checks below need Node, Python or the network, so `make verify` leaves them out. Run each one whose inputs you changed:

| You changed | Also run |
| --- | --- |
| `docs/reference/`, a file added to or taken from `docs/evidence/functions/`, a heading in `docs/lint.md`, `tools/highlight/palette.json` | `make generate`, before `make verify` |
| Go, shell, Python, TypeScript, JavaScript or CSS, or the settings of a linter | `make check-lint`, on Linux amd64; `make fix-lint` writes the safe fixes |
| `editors/vscode/`, `functions/`, `other-names.md`, `keywords.md` or `attributes.md` in `docs/reference/`, a heading in `docs/lint.md`, `tools/highlight/samples/`, `tools/release/platforms.sh`, the output of `pcm-lint` or `pcm-fmt` | `make check-vscode` |
| what the extension's package holds, or how it is built | `make vsix`, on Linux |
| `lexers/pygments/`, one of those four in `docs/reference/`, `tools/highlight/samples/`, `tools/highlight/palette.json` | `make check-pygments` |
| `lexers/pygments/`, or how the wheel is built | `make pygments-wheel` |
| `site/`, `docs/reference/`, a file added to or taken from `docs/evidence/functions/`, `docs/lint.md`, `docs/install.md`, `docs/fmt.md`, `editors/vscode/README.md`, `editors/vscode/syntaxes/`, `editors/vscode/src/guide-anchors.ts`, `editors/notepadpp/INSTALL.txt`, `lexers/pygments/README.md`, `tools/highlight/samples/`, `tools/highlight/palette.json`, `.github/ISSUE_TEMPLATE/mistake.yml`, the name or a heading of any file a site page links to | `make check-site`, on Linux amd64 |
| anything in the `make check-site` row, `tools/release/offline-copy.sh` | `make offline-copy`, on Linux amd64 with Chrome or Chromium |
| `editors/notepadpp/`, `tools/highlight/samples/` | `make notepadpp-zip` |

When a surface starts to read something new, add it to this table and to `CONTRIBUTING.md`.

When a gate fails, fix the code. Loosening one (a floor, a suppression, a skipped test, a strict option, a CI step) needs the user's say-so and a reason in `tools/ratchet/allowed.txt`; `make ratchet` compares with `origin/master` and fails without it.

After a fresh clone, run `git config core.hooksPath .githooks`.

## Landing a change

1. Before merging a branch to `master`, run `make premerge`. It pushes the branch to the private CI mirror (remote `mirror`) and waits for the run, on Linux and Windows amd64. CI runs only on the mirror.
2. Push `master` to origin after every merge. That puts the docs site online: `.github/workflows/deploy-site.yml` builds and deploys it, and tests nothing. So before you commit straight to `master`, run `make check-site` if the table above asks for it. The pre-push guard lets only `master` and `v*` tags through to origin, and blocks tag deletion.

## Conventions the gates cannot catch

- Code changes go test-first, red before green, one slice at a time (the `tdd` skill). Write the expected findings first: a `tools/corpus/` fragment's `// expect:` lines, then `Analyze` table cases in `internal/lint`. For the formatter, a `tools/fmt-corpus/` pair, then `Format` table cases in `internal/format`. Add a helper's unit test only for a branch `Analyze` cannot reach.
- `docs/reference/README.md` owns the names and meanings of the evidence labels. Whether a label fits its claim is a judgment call.
- `editors/notepadpp/CHECKLIST.txt` describes each highlighting sample line by line. When you change a sample, a color or a fold word, update its item.
- Harvested real scripts stay in `.scratch/corpus/` as evidence. Fixtures and examples are synthetic.
- The public-surface check only knows its pattern list. Write anything public in your own words: `sources/` and `.scratch/` are never copied to this repo's GitHub remote, its issues and PRs, or a document shared off this machine.
