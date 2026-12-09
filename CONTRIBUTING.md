# Contributing to the PCM Language Reference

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

`make check-docs` (part of `make verify`) asserts this document shape only: whether a label is *adequate* for the claim it supports stays a review judgement, checked by people, not by the gate.
