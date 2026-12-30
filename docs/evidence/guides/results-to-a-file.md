# Add a row of results to a file: evidence

The run behind the **Observed in CALYPSO** statement in this guide. The guide's whole script has no recorded run.

## A new file in the results folder

- **Claim:** `addToFile` creates a file in the folder that `getRESULTS` gives, and adds lines to it.
- **Script:** `outFile = getRESULTS()+"\pcm-test-1-out.txt"`, then `deleteFile(outFile)`, then `addToFile(outFile,"=== T1-01-START ===")`, `addToFile(outFile,"=== TIME "+dateAndTime()+" BUILD declared: CALYPSO 2021 ===")`, and after them one such call for each result, as `addToFile(outFile,"T1-01-01|"+text(v001))`. This is an excerpt from the first of several test scripts
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** After that script, the file held one line for each call, in the order of the calls.
- **Run by:** the maintainer
