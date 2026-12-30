---
name: qm
group: String Handling
task: Join and build Strings
description: "Double quotation mark as text."
calls:
  - qm()
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
old_citation: "“Character string functions in PCM” (p. 1-66)"
---

## Behavior

**Documented:** `qm()` represents double quotes as a character string; the manual’s example builds a quoted path as `qm()+"..."+qm()`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (p. 1-66).

**Observed in CALYPSO:** `qm()` produced one double-quote character, and the comparison `qm()==chr(34)` evaluated true (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). [Core syntax](../core-syntax.md#literals-and-built-in-values) documents the doubled-quote literal form as an alternative way to embed quotes in a string.
