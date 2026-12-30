# getRESULTS: evidence

## A path made with getRESULTS works in addToFile

- **Claim:** `getRESULTS()` joined with `\` and a file name gives a path that `addToFile` can use.
- **Script:** `outFile = getRESULTS()+"\pcm-test-1-out.txt"`, then `deleteFile(outFile)`, `addToFile(outFile,"=== T1-01-START ===")`, `addToFile(outFile,"=== TIME "+dateAndTime()+" BUILD declared: CALYPSO 2021 ===")`, and after them one such call for each result, as `addToFile(outFile,"T1-01-01|"+text(v001))`. This is an excerpt from the first of several test scripts
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `addToFile` wrote its lines to the file at this path.
- **Run by:** the maintainer
