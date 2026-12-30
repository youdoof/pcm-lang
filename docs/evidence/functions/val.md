# val: evidence

## A point and a comma both work

- **Claim:** `val("12.5")` gives the Number 12.5, and `val("3,75")` gives the Number 3.75.
- **Script:** `text(val("12.5"))` and `text(val("3,75"))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `12.5d` and `3.75d`. In the same script, `text(2.5)` gave `2.5d` too.
- **Run by:** the maintainer

## A Number stays the same

- **Claim:** `val(7)` gives `7`.
- **Script:** `text(val(7))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `7`
- **Run by:** the maintainer

## A String does not equal a Number

- **Claim:** `"5" == 5` gives `false`.
- **Script:** `"5" == 5` was assigned to a parameter, and the parameter was read with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `false`, with no message
- **Run by:** the maintainer
