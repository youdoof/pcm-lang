# About

The PCM Language Reference describes Parameter Coded Measurement (PCM), the scripting language of ZEISS CALYPSO measurement plans. It was checked against CALYPSO 2021. Other versions may differ.

## Not a ZEISS product

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

## Evidence labels

A label says where a statement comes from, so that you can judge how far to trust it. The Reference has [the exact rules](/docs/reference/README.md#evidence-labels).

### Documented

The CALYPSO 2021 manual says this, on the page given. The manual is ZEISS's *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902). Page numbers are the printed ones. A statement that follows from several documented facts has this label too, when the page shows how it follows.

The label does not mean that anyone ran it. Where a run showed something else, the page says so.

### Observed in CALYPSO

We ran this in CALYPSO 2021 and saw this result. The page says how it was run, for example with **Compute** in a measurement plan made for testing. The result holds for that version and that setup. Your plan or version may behave differently.

A reader can send the proof too. The statement then also says "reported by a reader" and links to the report.

### Linter-only

This describes `pcm-lint`, the program of this project that checks scripts. It says nothing about what CALYPSO does. Anyone can check it by running `pcm-lint`.

### Undocumented, not tested

CALYPSO 2021 has a function with this name. The manual doesn't mention it and we haven't run it. We don't know how to call it or what it does.

### No label

A statement that ends with "(not verified on an installed 2021 build)" has no support from the manual or from a run. Try it in a measurement plan made for testing before you rely on it.

## Report a mistake

Write in English or German. One person maintains this project in their spare time, so a reply may take a while.

- **With a GitHub account:** [fill in the form for a mistake](https://github.com/youdoof/pcm-lang/issues/new?template=mistake.yml). For a problem with a tool, use [the form for tools](https://github.com/youdoof/pcm-lang/issues/new?template=tool-problem.yml).
- **Without a GitHub account:** send a private message to Andrew Brogan on the [ZEISS Quality Forum](https://qualityforum.zeiss.com/). A useful report is copied into a public GitHub issue, without your name or any details of your parts.

Say which page is wrong and what is wrong with it. If it is about how CALYPSO behaves, these help too: your CALYPSO version, the smallest script that shows it, how you ran it, and what happened. Reports about any version are welcome. The Reference describes CALYPSO 2021 only, so it is corrected when the behavior also occurs there.

GitHub reports are public. Never send customer names, part data, pages of the CALYPSO manual, or files copied from CALYPSO. Check screenshots for them too.

If a bug could be used to harm someone, [report it privately](https://github.com/youdoof/pcm-lang/security/advisories/new) instead.

The [contributor guide](/CONTRIBUTING.md) says how to propose a change, and what proof a statement about CALYPSO needs.
