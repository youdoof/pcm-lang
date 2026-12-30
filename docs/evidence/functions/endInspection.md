# endInspection: evidence

## A value in the brackets gave 9999

- **Claim:** `endInspection("BOGUS")` gave `9999`, and the script continued.
- **Script:** `v064 = endInspection("BOGUS")`, with its value written to a file by `text(v064)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999`. The lines after the call ran. No dialog appeared during this script.
- **Run by:** the maintainer
