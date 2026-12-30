---
name: val
group: String Handling
task: Turn Numbers into Strings, and back
description: "Number that a text represents."
calls:
  - val(text)
arguments:
  - name: text
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
old_citation: "“Character string functions in PCM” (p. 1-66)"
---

## Behavior

**Documented:** `val(CharacterString)` returns the number represented by the character string; the manual’s example is `val("3278,45") = 3278,45`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (p. 1-66).

**Observed in CALYPSO:** `val("3,75")` produced the number `3.75` — the comma-separated decimal input yielded a decimal number — and `val(7)` passed the number through unchanged (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The display showed `3.75d`; see [How computed values display](../core-syntax.md#how-computed-values-display).
