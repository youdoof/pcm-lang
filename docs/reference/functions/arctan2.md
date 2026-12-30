---
name: arctan2
group: Mathematical Functions
task: Angles in degrees
description: "Arc tangent of the quotient of two numbers, in degrees."
calls:
  - arctan2(dividend, divisor)
arguments:
  - name: dividend
  - name: divisor
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
old_citation: "“Trigonometric Functions” (p. 1-62)"
---

## Behavior

**Documented:** `arctan2(value1,value2)` returns the arc tangent of the quotient `value1/value2` in degrees. See the CALYPSO 2021 PCM manual, “Trigonometric Functions” (p. 1-62).

**Observed in CALYPSO:** the quotient decides the result and no quadrant fix follows: `arctan2(1,1)` returned `45`, and `arctan2(1,-1)` returned `-45`, not `135` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Do not assume the two-argument arc tangent convention of a standard math library here. A one-argument call is an error, not a shortcut: `arctan2(1)` raised an internal error and returned the fallback `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).
