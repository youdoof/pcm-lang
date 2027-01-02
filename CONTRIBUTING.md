# Contributing

## Report a mistake

[Open an issue](https://github.com/youdoof/pcm-lang/issues/new/choose) and pick the form that fits: one is for a mistake in the Reference or site, the other for a problem with a tool. If neither fits, open a blank issue. Write in English or German.

One person maintains this project in their spare time, so a reply may take a while.

Reports about any CALYPSO version are welcome; say which version you use. A report about a version other than 2021 gets a label, such as `calypso-2024`. The Reference describes CALYPSO 2021 only, so it is corrected when the behavior also occurs there.

If a bug could be used to harm someone, [report it privately](https://github.com/youdoof/pcm-lang/security/advisories/new) instead.

## Propose a change

Open a pull request directly for a typo, a broken link or clearer wording.

Open an issue first for everything else: what CALYPSO does, the lists of PCM words and functions, a linter check, or code.

## Write or edit a page

Read [the voice guide](VOICE.md) before you write or edit a page. It says who the readers are and how the pages sound. The [glossary](GLOSSARY.md) has the words we use for things.

## What proof a statement needs

A labeled statement about CALYPSO, or a change to the lists of PCM words and functions, needs one of these:

- **Documented:** you name the section and printed page of the 2021 manual, and the maintainer checks that page.
- **Observed in CALYPSO:** the maintainer reproduces the behavior on CALYPSO 2021, or you send complete proof from CALYPSO 2021. Complete proof is a screenshot or recording that shows the CALYPSO version, the exact snippet, how it was run, and the result. The run also needs a record in the page's [evidence file](docs/evidence/README.md). If the proof is yours, the record says so and links to the issue.
- **Known from use** is for the maintainer's own experience. A reader's report without complete proof does not earn it.

A credible report with less than this can still help: it can change a labeled statement to one that starts with "Not verified:". It cannot add a labeled statement.

The [evidence labels](docs/reference/README.md#evidence-labels) are defined in the Reference.

## What never to post

Issues and pull requests are public. Never post:

- customer names
- part data
- pages of the CALYPSO manual; cite the section and page number instead
- files copied from CALYPSO

Check screenshots and recordings for these too.

## How pull requests are checked

1. Run `make verify` before you open the pull request. It needs Bash and Go 1.24.0 or later. If you changed code, also run `make check-lint`, which needs Linux amd64; `make fix-lint` fixes what it safely can. If you changed `editors/vscode/` or something it reads, also run `make check-vscode`, which needs Node 22.15 or later. The extension reads the function files, `other-names.md`, `keywords.md` and `attributes.md` in `docs/reference/`, the headings of `docs/lint.md`, `tools/highlight/samples/` and the output of `pcm-lint` and `pcm-fmt`. If you changed `lexers/pygments/`, one of those files in `docs/reference/`, `tools/highlight/samples/` or `tools/highlight/palette.json`, also run `make check-pygments`, which needs Python 3.9 or later. If you changed `lexers/pygments/`, run `make pygments-wheel` too. If you changed `site/`, `docs/reference/`, `docs/lint.md`, `docs/install.md`, `docs/fmt.md`, `editors/vscode/README.md`, `editors/vscode/syntaxes/`, `editors/vscode/src/guide-anchors.ts`, `editors/notepadpp/INSTALL.txt`, `lexers/pygments/README.md`, `tools/highlight/samples/`, `tools/highlight/palette.json`, `.github/ISSUE_TEMPLATE/mistake.yml`, or the name or a heading of any file that a site page links to, or added or removed a file in `docs/evidence/functions/`, also run `make check-site`, which needs Node 22.15 or later on Linux amd64. Then run `make offline-copy` too, also after a change to `tools/release/offline-copy.sh`. It needs the same, Python 3, and Google Chrome or Chromium.
2. The maintainer reads the change.
3. The maintainer then runs it on Linux and Windows in a private copy of this repository. The pull request itself shows no check results.

## Work with local evidence

The public reference and examples are self-contained. If you have local evidence, keep your copy of the 2021 manual under `sources/` and detailed notes under `.scratch/`. Both directories are ignored by Git and absent from a fresh clone. Keep links in the public reference usable without either directory.

## Check a claim

1. **Consult the 2021 manual.** In *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (61212-2721902), start with “PCM syntax” and “Variables in PCM” on printed p. 1-60 for basic syntax. Cite the edition, section, and printed page where available. A manual citation establishes what ZEISS documents.
2. **Check the claim on an installed build.** If you have an installed CALYPSO 2021 build, confirm the behavior with the smallest non-measuring snippet that distinguishes the outcomes in question, and record it as an observation as described below. When no build is available, write a statement that starts with `**Not verified:**`, as the last thing in its section, and cite no manual page as support for it.

## Record an observation

If you have an installed CALYPSO 2021 build, use the smallest non-measuring snippet that distinguishes the outcomes in question. For language checks, use a scratch measurement plan and an entry point such as PCM editor **Compute**. The record goes into the page's evidence file, in the form that [its README](docs/evidence/README.md) describes. It needs:

- The exact snippet and the installed 2021 build identifier.
- The entry point, including what was selected for **Compute**, and any measurement-plan context needed to repeat the check.
- The observed behavior, any diagnostic as shown, and any returned or displayed value. State when there was no diagnostic or numeric result.

The page itself carries no build and no date: only the label, with a link to the record. [Keep the evidence rules on a page](#keep-the-evidence-rules-on-a-page) says which form of link `make verify` accepts. Use the Reference's [evidence rules](docs/reference/README.md#evidence-labels) when a run, the manual and experience disagree.

## Write a rule's evidence once

A rule's evidence is written once, in its `docs/lint.md` section: exactly one of four bold labels, `**Documented:**`, `**Observed in CALYPSO:**`, `**Known from use:**` or `**Linter-only:**`, or a `**Not verified:**` bullet when none applies. The proof is in [`docs/evidence/lint.md`](docs/evidence/lint.md). A decision ticket cites the section heading and does not restate the label; the guide section stays the single home for the label.

`make check-docs` (part of `make verify`) checks this shape. Whether a label is *adequate* for the claim it supports stays a review judgment, checked by people, not by the gate.

Tag a PCM script ` ```pcm `, the output of a tool ` ```text `, and a command ` ```sh ` or ` ```powershell `. `make check-docs` checks the tags of scripts and output in `docs/lint.md`, `docs/fmt.md`, `docs/reference/`, `examples/` and `site/content/`. In the two guides, a command takes `sh` only. The check ignores the tag of a block that is marked as not a script in the other places, and it does not read `docs/install.md`.

`make check-docs` also runs the examples in `docs/lint.md` and `docs/fmt.md`, and both tools over every script in `examples/`, `docs/reference/` and `site/content/`. `pcm-fmt` must leave a script there unchanged and print no note, and `pcm-lint` must find nothing. To publish an example with a mistake on purpose, or a code block that is not a script, mark it with an HTML comment. Another comment marks a block that shows what `pcm-lint` prints for the script before it, and the check compares the two. The comment at the top of [`cmd/docscheck/published.go`](cmd/docscheck/published.go) describes the markers.

## Keep the evidence rules on a page

`make verify` holds every page of the docs site to these rules, a new page too. If a check fails, repair the page.

- **No run date and no build number.** Both belong in the evidence file. A date in code passes, because a script may show one.
- **A link behind each Observed in CALYPSO.** It leads to an evidence file and stands after the label, before the next label or heading, so one link can serve a group of statements: `([record](/docs/evidence/control-flow.md#heading))`. A path from the root of the repository and one from the page's folder both work. A function's page needs no link in its text, only its evidence file: its card links there.
- **Links that work.** The evidence file and the heading must exist.
- **No evidence file without its page.** The page links to it, or, for a function, uses the label Observed in CALYPSO. `docs/evidence/guides/foo.md` belongs to `site/content/guides/foo.md`, and `docs/evidence/parameters.md` to `docs/reference/parameters.md`.
- **`**Not verified:**` at the start** of a statement that nothing backs. No other wording marks one.

## Say more about one function

The facts about functions stand in three places in `docs/reference/`:

- **`functions/<name>.md`** holds everything about one function: the facts in a YAML block, and an example, a common mistake and notes below. Every function that the manual documents has such a file, and so do some undocumented ones.
- **`other-names.md`** holds a row for every other name that CALYPSO recognizes: the other undocumented functions, DMIS names, `and`, `or` and `not`, and block names such as `for_next`. The top of the page explains the columns. The docs site shows only the names of the undocumented functions.
- **`function-groups.md`** holds the groups, in the order in which the docs site lists them. The text about all groups stands above them. The docs site shows it from the comment there on. Each heading is a group, with one sentence about it below, a warning if it needs one, and then its tasks in order, one on each line that starts with `- `. So its text cannot hold such a list, and nothing may stand below the tasks. Each task needs a function that names it. The page names no function.

A name stands in only one of the first two. Behavior that several functions share stays on a topic page, such as `docs/reference/core-syntax.md`, and links to the functions.

After a change, also after you add or remove an evidence file in `docs/evidence/functions/`, run `make generate` and commit the files it writes. It names the file and line of anything it refuses. `make verify` also runs the scripts in these files through both tools.

### The YAML block

A file starts like this:

```markdown
---
name: round
group: Mathematical Functions
task: Round and convert numbers
description: Rounds a Number to a set number of decimal places.
calls:
  - round(value, [places])
arguments:
  - name: value
    type: Number
    text: The Number to round.
  - name: places
    type: Number
    text: How many decimal places to keep. If you leave it out, you get a whole number.
returns:
  type: Number
  text: The rounded Number.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---
```

| Field | Rule |
| --- | --- |
| `name` | The same as the file name. |
| `group` | A heading of `function-groups.md`. It is `Undocumented functions` exactly when the manual doesn't document the function. |
| `task` | One of that group's tasks. Two groups can have a task of the same name. |
| `description` | One sentence with a full stop. |
| `calls` | One or more call forms, as described below. |
| `arguments` | Every name in the call forms, without brackets, in the order in which they first appear. Each has a `name`, a `type` and a `text`. Leave the field out when no call form has an argument. |
| `repeats` | Only for `inquireParameterList`, with the value 2: its last two arguments repeat together. |
| `returns` | A `type` and a `text`. Leave the field out when the function returns nothing or nobody knows what. |
| `labels` | One or two [evidence labels](docs/reference/README.md#evidence-labels), in brackets. They cover the call forms, the arguments and the return value. Observed in CALYPSO needs an evidence file, `docs/evidence/functions/<name>.md`. |
| `manual` | The printed pages alone, as `p. 1-64` or `pp. 1-67–1-68`. It goes with the label `Documented`: a file has both or neither. |
| `warning` | What can go wrong, without "Warning:" in front. The functions listed as `Warned` in `internal/vocabulary/functionset.go` need one, and no other has one. |

A type is `String`, `Number`, `Boolean`, `List`, `Point`, `Vector` or `Any`. Join several with "or", as in `String or Number`. Write `unknown` when nobody knows.

In a call form:

- `[name]` is an optional argument. The commas stay outside the brackets, with a space after each.
- `...` comes last and repeats the argument before it.
- `.attribute` after the call stands for the attribute to read from the result.

Each value stands on one line, and the block has no empty lines or comments. Put a value in double quotes when it:

- holds `: ` or ` #`, or ends with a colon
- starts with a character that means something in YAML, such as a backtick, `[`, `*`, `-` or `"`
- would be read as something other than text, such as `12`, `true`, `no` or a date

Quotes never hurt around a value that is text. Inside them, write `\"` for a double quote and `\\` for a backslash.

### Below the block

The text below the block has no title. It holds these parts in this order, and leaves out what it does not need:

- `## Example`: a script, with each result beside it as a comment.
- `## Common mistake`: the wrong way and the right way in one script, then one line that says why.
- `## Notes`: bullets. Those that start with `**Not verified:**` come last.

On a wide window the docs site shows the first two beside the card, and the notes below it. The card holds what the block says: the call forms, the arguments, the return value under a double line, and a last row with the labels, the manual page and a link to the evidence file, `docs/evidence/functions/<name>.md`, if there is one. The type `unknown` shows as "Not known". A `warning` stands in a box below the card and gives it a red border.

The editors show the block too, without its links:

- **VS Code, completion:** the call forms, the description, the warning and what the function returns.
- **VS Code, call hint:** the call forms, the description, the warning, and the type and text of the current argument. `repeats` says which argument that is. The hint of an undocumented function starts with "Not in the manual.", and completion never offers one.
- **Notepad++, call tip:** the call form, the description and the warning. An undocumented function has none.

The example of a function that needs a warning must not call that function: write `//` in front of the call.

Links here are relative to `docs/reference/functions/`. Links in the block, in `function-groups.md` and in `other-names.md` are relative to `docs/reference/`.

The docs site lists each function under its `task`, and marks one with a `warning` there.

## Add a page

Use [Diátaxis](https://diataxis.fr) as a test for a new page. Each page is one kind: a tutorial, a how-to guide, reference or explanation. It links to the other kinds instead of mixing them in. Existing pages do not need to be reorganized.
