# addToFile: evidence

## A new file gets one line for each call

- **Claim:** After `deleteFile` was called for a file, `addToFile` created the file and added one line for each call, in the order of the calls.
- **Script:** `outFile = getRESULTS()+"\pcm-test-1-out.txt"`, then `deleteFile(outFile)`, then one `addToFile(outFile,…)` call for each line, as an excerpt from the first of several test scripts
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** After that script, the file held one line for each call, in the order of the calls.
- **Run by:** the maintainer
