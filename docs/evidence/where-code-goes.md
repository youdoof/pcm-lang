# Where code goes and when it runs: evidence

Records behind the **Observed in CALYPSO** statements on [Where code goes and when it runs](/docs/reference/where-code-goes.md).

## Compute shows the value of an expression

- **Claim:** In the PCM editor, **Compute** displays the value of `7/2` when only that is selected.
- **Script:** `7/2` on a line by itself, with only that selected
- **Run with:** **Compute** in the PCM editor, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `3.500000`
- **Run by:** the maintainer

## A path made with getRESULTS

- **Claim:** `getRESULTS()` joined with `\` and a file name gives a path that `addToFile` can use.
- **Script:** the expression `getRESULTS()+"\coupon-out.txt"`, used as the file name of `addToFile`; excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `addToFile` created the output file with this path and added lines to it. No dialog appeared.
- **Run by:** the maintainer
