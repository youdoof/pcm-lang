# copyFile: evidence

## One name draws a warning

- **Claim:** `copyFile("a")` draws the warning `Two filenames must be given to this function.` and gives `9999`.
- **Script:** `v029 = copyFile("a")` and, later, `text(v029)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warning `Two filenames must be given to this function.` and the value `9999`
- **Run by:** the maintainer
