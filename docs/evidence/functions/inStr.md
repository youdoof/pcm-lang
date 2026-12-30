# inStr: evidence

## Positions count from the first character

- **Claim:** `inStr("abcdef","cd")` gives `3`, and `inStr(4,"abcabc","bc")` gives `5`.
- **Script:** `text(inStr("abcdef","cd"))` and `text(inStr(4,"abcabc","bc"))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `3` and `5`
- **Run by:** the maintainer

## The start index in the last place gives 9999

- **Claim:** `inStr("abcabc","bc",4)` gives `9999`.
- **Script:** `text(inStr("abcabc","bc",4))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `9999`. The same script also drew an internal-error message. Which call drew it is not recorded.
- **Run by:** the maintainer

## No match gives 0

- **Claim:** `inStr("abc","z")` gives `0`.
- **Script:** `text(inStr("abc","z"))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `0`
- **Run by:** the maintainer
