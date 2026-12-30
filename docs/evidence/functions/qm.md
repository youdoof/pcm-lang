# qm: evidence

## The same as chr(34)

- **Claim:** `qm() == chr(34)` gives `true`.
- **Script:** `text(qm()==chr(34))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `true`
- **Run by:** the maintainer

## Two quotation marks give one

- **Claim:** Two quotation marks inside a String give one.
- **Script:** `"say ""hi"""`, written to a file, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `say "hi"`
- **Run by:** the maintainer

## One quotation mark on each side

- **Claim:** `qm()` gives a double quotation mark.
- **Script:** `qm()+"|"+qm()`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `"|"`
- **Run by:** the maintainer
