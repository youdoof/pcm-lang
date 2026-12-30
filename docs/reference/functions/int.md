---
name: int
group: Mathematical Functions
task: Round and convert numbers
description: "Whole-number part of a number."
calls:
  - int(value)
arguments:
  - name: value
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
old_citation: "“Other functions” (p. 1-64)"
---

## Behavior

**Documented:** `int(value)` returns the integral proportion of the value. The manual’s example is `int(34.5674) = 34`. See the CALYPSO 2021 PCM manual, “Other functions” (pp. 1-63–1-64).

The manual states no sign convention for negative values. **Observed in CALYPSO:** `int` truncates toward zero — `int(34.5674)` returned `34` and `int(-2.7)` returned `-2` (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).
