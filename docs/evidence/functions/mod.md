# mod: evidence

## 22 by 8 leaves 6

- **Claim:** `mod(22,8)` gives `6`.
- **Script:** `text(mod(22,8))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `6`
- **Run by:** the maintainer

## With one minus sign, two runs took the sign of the second value

- **Claim:** `mod(-7,3)` gives `2`, and `mod(7,-3)` gives `-2`.
- **Script:** `text(mod(-7,3))` and `text(mod(7,-3))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `2` and `-2`
- **Run by:** the maintainer

## With one value the result is 0

- **Claim:** `mod(7)` gives `0`.
- **Script:** `v013 = mod(7)`, then `text(v013)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `0`. An internal error window came up in this part of the test. It names no line, so whether this line caused it is not recorded
- **Run by:** the maintainer
