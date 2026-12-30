# renameFile: evidence

## With one name

- **Claim:** `renameFile` with only one name draws a warning, and the result stored from it is `0`.
- **Script:** `v029 = copyFile("a")`, then `v030 = renameFile("a")`, and later `text(v030)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Two filenames must be given to this function.` came up twice. `v030` was `0`.
- **Run by:** the maintainer
