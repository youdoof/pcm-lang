---
name: round
group: Mathematical Functions
task: Round and convert numbers
description: "Number rounded to a set number of decimal places."
calls:
  - round(value, [places])
arguments:
  - name: value
  - name: places
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
old_notes: "Without `places`, the result has no decimal places."
old_citation: "“Other functions” (p. 1-64)"
---

## Behavior

**Documented:** `round(value[,figures])` returns the value rounded to the given number of places — zero places when the second argument is omitted. The manual’s example is `round(35.335,2) = 35.34`. See the CALYPSO 2021 PCM manual, “Other functions” (pp. 1-63–1-64).

The manual states no sign convention for ties or for negative values. **Observed in CALYPSO:** `round` ties away from zero — `round(2.5)` returned `3` and `round(-2.5)` returned `-3` — and `round(35.335,2)` returned `35.34`, matching the manual’s example (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).
