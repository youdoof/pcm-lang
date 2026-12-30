# mid: evidence

## The third value is a length

- **Claim:** `mid("abcdef",2,3)` gives `bcd`, and `mid("abcdef",2,4)` gives `bcde`.
- **Script:** `mid("abcdef",2,3)`, `mid("abcdef",2,4)` and, to compare, `subStr("abcdef",2,4)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `bcd`, `bcde` and, for `subStr`, `bcd`
- **Run by:** the maintainer

## Without a length you get the rest

- **Claim:** `mid("abcdef",4)` gives `def`.
- **Script:** `mid("abcdef",4)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `def`
- **Run by:** the maintainer

## A length past the end gives what is there

- **Claim:** `mid("abc",2,10)` gives `bc`.
- **Script:** `mid("abc",2,10)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `bc`
- **Run by:** the maintainer
