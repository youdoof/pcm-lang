# min: evidence

## The smallest of the values

- **Claim:** `min(3,9)` gives `3`.
- **Script:** `text(min(3,9))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `3`
- **Run by:** the maintainer

## A result with many zeros

- **Claim:** After `v079 = min(1e-5, 2)`, `text(v079)` gives `0.000010000000000`.
- **Script:** `v079 = min(1e-5, 2)`, then `text(v079)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `0.000010000000000`
- **Run by:** the maintainer
