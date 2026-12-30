---
name: mod
group: Mathematical Functions
task: Round and convert numbers
description: "Remainder after dividing one number by another."
calls:
  - mod(dividend, divisor)
arguments:
  - name: dividend
  - name: divisor
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
old_citation: "“Other functions” (p. 1-64)"
---

## Behavior

**Documented:** `mod(value1,value2)` returns `value1` modulo `value2`. The manual’s example is `mod(22,8) = 6`. See the CALYPSO 2021 PCM manual, “Other functions” (pp. 1-63–1-64).

The manual states no sign convention for negative values or for a negative divisor. **Observed in CALYPSO:** `mod` takes the divisor’s sign — `mod(22,8)` returned `6`, `mod(-7,3)` returned `2`, and `mod(7,-3)` returned `-2` (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).
