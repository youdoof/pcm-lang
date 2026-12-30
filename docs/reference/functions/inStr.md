---
name: inStr
group: String Handling
task: Search and cut Strings
description: "Position of the first match of one text in another."
calls:
  - inStr([startIndex], text, search)
arguments:
  - name: startIndex
  - name: text
  - name: search
labels: [Documented, Observed in CALYPSO]
manual: p. 1-65
old_citation: "“Character string functions in PCM” (p. 1-65)"
---

## Example

```pcm
// Search the whole text
first = inStr("abcdef", "cd")

// Start at the fourth character
later = inStr(4, "abcabc", "bc")
```

**Observed in CALYPSO:** the first call returns `3` and the second returns `5` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Both results count from the first character of the text.

## Behavior

**Documented:** the manual’s string-function table gives `inStr([startIndex,] character string1, character string2)` — the position of the first occurrence of `string2` within `string1` after the `startIndex`-th character, or from the first character when no start index is given. The printed examples are `inStr(3,"Position","o") = 7` and `inStr("Position","o") = 2`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (pp. 1-65–1-66).

**Observed in CALYPSO:** the start index comes first, as the manual’s table shows: `inStr(4,"abcabc","bc")` returned `5`, and the same search written with the start index last — `inStr("abcabc","bc",4)` — returned the error fallback `9999` instead of searching. Two-argument `inStr("abcdef","cd")` returned `3`, and a search that finds no occurrence returned `0` — not the error fallback (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). If a three-argument `inStr` returns `9999`, check that the start index is the first argument.
