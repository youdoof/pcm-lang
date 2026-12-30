# About

The PCM Language Reference describes Parameter Coded Measurement (PCM), the scripting language of ZEISS CALYPSO measurement plans. It was checked against CALYPSO 2021. Other versions may differ.

## Not a ZEISS product

This is not an official ZEISS product.

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

## Evidence labels

A label says where a statement comes from, so that you can judge how far to trust it. The Reference has [the exact rules](/docs/reference/README.md#evidence-labels).

### Documented

The CALYPSO 2021 manual says this, on the page given. The label does not mean that anyone ran it. The manual is ZEISS's *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902). Page numbers are the printed ones.

### Observed in CALYPSO

Someone ran this in CALYPSO 2021 and saw this result. The label links to the record: the script, how it was run, and what happened. Your plan or version may behave differently. If a reader sent the proof, the record says so and links to the report.

### Known from use

The maintainer has used this in CALYPSO 2021 and it worked as described. There is no record of a run to show you.

### Not tested

CALYPSO 2021 has a function with this name. The manual doesn't mention it and we haven't tried it. We don't know how to call it or what it does.

On an attribute, the label means that only its name is known, not what it gives.

### Not verified

Nothing backs a statement that starts with "Not verified:". Try it in a measurement plan made for testing before you rely on it.

### Linter-only

This describes `pcm-lint`, not CALYPSO. Run `pcm-lint` to check it.

## Report a mistake

Write in English or German. One person maintains this project in their spare time, so a reply may take a while.

- **With a GitHub account:** [fill in the form for a mistake](https://github.com/youdoof/pcm-lang/issues/new?template=mistake.yml). For a problem with a tool, use [the form for tools](https://github.com/youdoof/pcm-lang/issues/new?template=tool-problem.yml).
- **Without a GitHub account:** send a private message to Andrew Brogan on the [ZEISS Quality Forum](https://qualityforum.zeiss.com/). A useful report is copied into a public GitHub issue, without your name or any details of your parts.

Say which page is wrong and what is wrong with it. If it is about how CALYPSO behaves, these help too: your CALYPSO version, the smallest script that shows it, how you ran it, and what happened. Reports about any version are welcome. The Reference describes CALYPSO 2021 only, so it is corrected when the behavior also occurs there.

GitHub reports are public. Never send customer names, part data, pages of the CALYPSO manual, or files copied from CALYPSO. Check screenshots for them too.

If a bug could be used to harm someone, [report it privately](https://github.com/youdoof/pcm-lang/security/advisories/new) instead.

The [contributor guide](/CONTRIBUTING.md) says how to propose a change, and what proof a statement about CALYPSO needs.
