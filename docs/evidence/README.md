# Evidence files

These files record the runs behind the label **Observed in CALYPSO**. The pages of the Reference explain; these files prove.

A page has an evidence file only when a statement on it rests on a run. The file has the page's path: `docs/reference/functions/mod.md` has `docs/evidence/functions/mod.md`, and `docs/lint.md` has `docs/evidence/lint.md`.

Each statement gets a heading and these entries:

- **Claim:** the statement, in one sentence
- **Script:** exactly what ran. If only some lines of a longer script matter, give those lines and say that they are an excerpt
- **Run with:** the entry point, such as **Compute**, and the measurement plan
- **Build:** the CALYPSO version and build
- **Date**
- **Result:** values, messages and warnings, as shown
- **Run by:** the maintainer, or a reader, with a link to the issue

An entry that an old record lacks says "not recorded". Never fill it in from memory.

## The build of 2026-12-08

The runs of 2026-12-08 were made on an installed CALYPSO that reports its working directory under a `CALYPSO 7.2` path. The maintainer confirmed on that day that this path is the CALYPSO 2021 release. Later records can rely on this and need not show it again.
