---
source: docs/reference/functions/
---

# Built-in functions

<!--
Maintainers: the groups and their tables come from site/data/functions.json, by
layouts/_shortcodes/functions-list.html. "source" above is the folder most of
those facts stand in. "View on GitHub" and links to that folder lead by it.
-->

This page catalogs every PCM name that ZEISS CALYPSO 2021 recognizes as a built-in function or control-flow keyword. The groups are described [below](#the-groups); the Category column carries the finer grouping the manual or the build uses within a group. Each row gives the name, how to call it, what it does in one line, its category, its manual citation, its [evidence status](#evidence-statuses), and discrepancy notes. **Call, Description, and Notes are Documented from the row’s citation unless the note says otherwise**; [the next section](#how-to-read-call-description-and-notes) says how a note marks an exception. A name that is a link leads to a page with an example or fuller behavior claims for that function. Behavior that several functions share is on the other reference pages. The statement words, operators, and built-in values have [their own page](/docs/reference/keywords.md).

## How to read Call, Description, and Notes

- **A dash** means that nothing is recorded here. A name the manual does not document never gets a guessed call form. The [keywords page](/docs/reference/keywords.md) describes `and`, `or`, `not`, and the words that the block names are made of.
- **Parameter names** describe the value to pass. They are this page’s own short names, not always the manual’s.
- **`[name]`** is an optional parameter. The commas stay outside the brackets; when you leave out a parameter, leave out its comma too, unless Notes says to keep the empty place. Optional parameters stand where the manual puts them, which is not always last.
- **`...`** repeats the parameter before it as often as needed.
- **`.attribute`** after the call stands for the attribute to read from the result.
- **Several call forms** stand on separate lines of the cell. Notes explains optional parameters that depend on each other.
- **Notes** carry no label of their own when they are Documented: the fact stands in the manual’s entry for the name, which starts on the cited page, or on another page the note gives. A row with no citation gives the page wherever its note quotes the manual. Three kinds of sentence are not Documented, and each says so:
  - “Exercised by coupon bundle …” and sentences marked **Observed in CALYPSO** record a run. “Exercised by” says only that the name ran. In a row that has it, **Documented** marks where the manual takes over.
  - “This page …” marks this page’s own reading where the manual is unclear, contradicts itself, or has a misprint. No run has checked it.
  - “The build …” states what the 2021 build’s function tables hold, and nothing about behavior.

## The groups

The groups have the names and the order of the PCM editor’s own function window, **Edit > Function**. The maintainer confirmed both on CALYPSO 2021 on 2026-12-28. The names for which the window has no group are under [Not in the Editor’s List](#not-in-the-editors-list). The smaller text under a heading gives the manual’s section names.

Which group a name is in follows the build’s function tables, with these exceptions:

- `and`, `or`, and `not` stand together under Operators. The build has `not` in its math table and has no function-table row for the other two.
- `getActualCurvePoint` and `defineCFAttribute` are under Measurement Functions, although neither is in those tables. Their notes say more.

The window was not compared name by name, so it may list a name in another group.

{{% functions-list %}}

## Provenance

- **Manual citations lead.** Each citation gives the section title and printed page in ZEISS’s *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902), the same citation format the rest of this reference uses. Where a name’s group and the manual’s section differ, the citation names the manual’s section. A dash in the citation column means a text search across the manual’s PCM chapter found no documentation of the name.
- **Presence cross-check.** Every name was also cross-checked for presence against the 2021 build’s function tables. Names found only there are recorded as identifiers — runtime-observable names any PCM user can see — never as verbatim vendor source text, decompiled bodies, or quoted predictions.
- **Evidence statuses.** Every row reuses the [evidence labels](/docs/reference/README.md#evidence-labels) defined for this reference; a row that carries neither label says so plainly.

## Evidence statuses

Every row carries one of the two [evidence labels](/docs/reference/README.md#evidence-labels), or states plainly that it carries neither. As that definition allows for a catalog page, the observed check is stated once here for all rows: the **Observed in CALYPSO** rows were exercised by the combined [test coupon](/GLOSSARY.md) run on an installed CALYPSO 2021 build, **Compute** on an idle scratch plan, 2026-12-08, or, where a row's notes say so, by coupon bundle 1 or coupon bundle 2 on CALYPSO 2021 build 7.2.20, **Compute** on an idle scratch plan, 2026-12-17.

The status describes the name, not the Call, Description, and Notes cells.

- **Observed in CALYPSO.** The name ran in one of those sessions; the row records that fact, and the observed behavior claims live on the function’s own page or on the other reference pages.
- **Documented.** The manual documents the name — the citation column gives the page — and catalog rows are unprobed unless a row states otherwise. This status is itself a discrepancy flag: every such row is manual-documented surface that no coupon run has covered yet.
- **Neither label.** The name carries no manual citation and no coupon run has exercised it. Its presence in the 2021 build’s function tables is the identifier-level fact the row records; the status is itself a discrepancy flag for documentation gaps and tooling targets.
