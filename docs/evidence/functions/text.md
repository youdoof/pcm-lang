# text: evidence

## Two values are joined with nothing between them

- **Claim:** `text("n=",42)` gives `n=42`.
- **Script:** `text("n=",42)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `n=42`
- **Run by:** the maintainer

## A Boolean is joined as a word

- **Claim:** `text("a",not false)` gives `atrue`.
- **Script:** `text("a",not false)` was assigned to a parameter, and the parameter was read with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `atrue`
- **Run by:** the maintainer

## The decimal 2.5 ends in d

- **Claim:** `text(2.5)` gives `2.5d`.
- **Script:** `text(2.5)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `2.5d`
- **Run by:** the maintainer

## 7/2, read from a parameter, has fifteen decimal places

- **Claim:** After `7/2` is assigned to a parameter, `text` of that parameter gives `3.500000000000000`.
- **Script:** `7/2` was assigned to a parameter, and the parameter was read with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `3.500000000000000`
- **Run by:** the maintainer
