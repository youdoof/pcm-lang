# addToFile: evidence

## A new file gets one line for each call

- **Claim:** After `deleteFile` was called for a file, `addToFile` created the file and added one line for each call, in the order of the calls.
- **Script:** `outFile = getRESULTS()+"\pcm-test-1-out.txt"`, then `deleteFile(outFile)`, then `addToFile(outFile,"=== T1-01-START ===")`, `addToFile(outFile,"=== TIME "+dateAndTime()+" BUILD declared: CALYPSO 2021 ===")`, and after them one such call for each result, as `addToFile(outFile,"T1-01-01|"+text(v001))`. This is an excerpt from the first of several test scripts
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** After that script, the file held one line for each call, in the order of the calls.
- **Run by:** the maintainer
