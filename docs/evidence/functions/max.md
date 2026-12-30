# max: evidence

## The largest of the values

- **Claim:** `max(1,2,5,8,3)` gives `8`, and `max(3,9)` gives `9`.
- **Script:** `text(max(1,2,5,8,3))` on 2026-12-08; `v069 = max(3, 9)`, then `text(v069)`, on 2026-12-23; as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded for the run of 2026-12-08; 7.2.20 for the run of 2026-12-23
- **Date:** 2026-12-08, 2026-12-23
- **Result:** `8` and `9`
- **Run by:** the maintainer

## Negative values

- **Claim:** `max(-9, -3)` gives `-3`.
- **Script:** `v073 = max(-9, -3)`, then `text(v073)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `-3`
- **Run by:** the maintainer

## A result with many zeros

- **Claim:** After `v084 = max(0, .5)`, `text(v084)` gives `0.500000000000000`.
- **Script:** `v084 = max(0, .5)`, then `text(v084)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `0.500000000000000`
- **Run by:** the maintainer
