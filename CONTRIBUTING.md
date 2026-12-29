# Contributing

## Report a mistake

[Open an issue](https://github.com/youdoof/pcm-lang/issues/new/choose) and pick the form that fits: one is for a mistake in the Reference or site, the other for a problem with a tool. If neither fits, open a blank issue. Write in English or German.

One person maintains this project in their spare time, so a reply may take a while.

Reports about any CALYPSO version are welcome; say which version you use. A report about a version other than 2021 gets a label, such as `calypso-2024`. The Reference describes CALYPSO 2021 only, so it is corrected when the behavior also occurs there.

If a bug could be used to harm someone, [report it privately](https://github.com/youdoof/pcm-lang/security/advisories/new) instead.

## Propose a change

Open a pull request directly for a typo, a broken link or clearer wording.

Open an issue first for everything else: what CALYPSO does, the lists of PCM words and functions, a linter check, or code.

## What a claim about CALYPSO needs

A labelled claim about CALYPSO, or a change to the lists of PCM words and functions, needs one of these:

- **Documented:** you name the section and printed page of the 2021 manual, and the maintainer checks that page.
- **Observed in CALYPSO:** the maintainer reproduces the behavior on CALYPSO 2021, or you send complete proof from CALYPSO 2021. Complete proof is a screenshot or recording that shows the CALYPSO version, the exact snippet, how it was run, and the result. A claim that rests on your proof says "reported by a reader" and links the issue.

A credible report with less than this can still help: it can change a labelled claim to `(not verified on an installed 2021 build)`. It cannot add a labelled claim.

The [evidence labels](docs/reference/README.md#evidence-labels) are defined in the Reference.

## What never to post

Issues and pull requests are public. Never post:

- customer names
- part data
- pages of the CALYPSO manual; cite the section and page number instead
- files copied from CALYPSO

Check screenshots and recordings for these too.

## How pull requests are checked

1. Run `make verify` before you open the pull request. It needs Bash and Go 1.24.0 or later. If you changed code, also run `make check-lint`, which needs Linux amd64; `make fix-lint` fixes what it safely can. If you changed `editors/vscode/` or something it reads, also run `make check-vscode`, which needs Node 22.15 or later. The extension reads the word, function and attribute pages in `docs/reference/`, the headings of `docs/lint.md`, `tools/highlight/samples/` and the output of `pcm-lint` and `pcm-fmt`. If you changed `lexers/pygments/`, one of those word, function and attribute pages, `tools/highlight/samples/` or `tools/highlight/palette.json`, also run `make check-pygments`, which needs Python 3.9 or later. If you changed `lexers/pygments/`, run `make pygments-wheel` too. If you changed `site/`, a page in `docs/` or `examples/`, `editors/vscode/README.md`, `editors/vscode/syntaxes/`, `editors/notepadpp/INSTALL.txt`, `lexers/pygments/README.md`, `tools/highlight/samples/`, `tools/highlight/palette.json` or `.github/ISSUE_TEMPLATE/mistake.yml`, also run `make check-site`, which needs Node 22.15 or later on Linux amd64.
2. The maintainer reads the change.
3. The maintainer then runs it on Linux and Windows in a private copy of this repository. The pull request itself shows no check results.

## Work with local evidence

The public reference and examples are self-contained. If you have local evidence, keep your copy of the 2021 manual under `sources/` and detailed notes under `.scratch/`. Both directories are ignored by Git and absent from a fresh clone. Keep links in the public reference usable without either directory.

## Check a claim

1. **Consult the 2021 manual.** In *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (61212-2721902), start with “PCM syntax” and “Variables in PCM” on printed p. 1-60 for basic syntax. Cite the edition, section, and printed page where available. A manual citation establishes what ZEISS documents.
2. **Check the claim on an installed build.** If you have an installed CALYPSO 2021 build, confirm the behavior with the smallest non-measuring snippet that distinguishes the outcomes in question, and record it as an observation as described below. When no build is available, state the behavior plainly and end the claim with `(not verified on an installed 2021 build)`; cite no manual page as support for it.

## Record an observation

If you have an installed CALYPSO 2021 build, use the smallest non-measuring snippet that distinguishes the outcomes in question. For language checks, use a scratch measurement plan and an entry point such as PCM editor **Compute**. In local notes, retain:

- The exact snippet and the installed 2021 build identifier.
- The entry point, including what was selected for **Compute**, and any measurement-plan context needed to repeat the check.
- The observed behavior, any diagnostic as shown, and any returned or displayed value. State when there was no diagnostic or numeric result.

Label an observation with its build and context. Use the reference's [evidence rules](docs/reference/README.md#evidence-labels) to resolve disagreements and explain what remains unverified.

## Write a rule's evidence once

A rule's evidence is written once, in its `docs/lint.md` section: exactly one bold label (`**Documented:**`, `**Observed in CALYPSO:**`, or `**Linter-only:**`), or — only when no bold label applies — the claim ends with the inline clause `(not verified on an installed 2021 build)`. A decision ticket cites the section heading and does not restate the label; the guide section stays the single home for the evidence.

`make check-docs` (part of `make verify`) checks this shape. Whether a label is *adequate* for the claim it supports stays a review judgement, checked by people, not by the gate.

Tag a PCM script ` ```pcm `, the output of a tool ` ```text `, and a command ` ```sh ` or ` ```powershell `. `make check-docs` checks the tags of scripts and output in `docs/lint.md`, `docs/fmt.md`, `docs/reference/`, `examples/` and `site/content/`. In the two guides, a command takes `sh` only. The check ignores the tag of a block that is marked as not a script in the other places, and it does not read `docs/install.md`.

`make check-docs` also runs the examples in `docs/lint.md` and `docs/fmt.md`, and both tools over every script in `examples/`, `docs/reference/` and `site/content/`. `pcm-fmt` must leave a script there unchanged and print no note, and `pcm-lint` must find nothing. To publish an example with a mistake on purpose, or a code block that is not a script, mark it with an HTML comment. Another comment marks a block that shows what `pcm-lint` prints for the script before it, and the check compares the two. The comment at the top of [`cmd/docscheck/published.go`](cmd/docscheck/published.go) describes the markers.

## Say more about one function

A function's row in `docs/reference/builtins.md` holds its call forms, description and notes. An example, or behavior that only this function has, goes in `docs/reference/functions/<name>.md`. The file is optional. It starts with `# <name>` and holds `## Example`, `## Behavior`, or both in that order. Link the function's name in `builtins.md` to the file. The docs site shows it on the function's page. Behavior that several functions share stays on a topic page, such as `docs/reference/expressions.md`, and links to the functions. `make verify` checks the form of these files and runs their scripts through both tools.

## Add a page

Use [Diátaxis](https://diataxis.fr) as a test for a new page. Each page is one kind: a tutorial, a how-to guide, reference or explanation. It links to the other kinds instead of mixing them in. Existing pages do not need to be reorganized.
