# getRESULTS: evidence

## A path made with getRESULTS works in addToFile

- **Claim:** `getRESULTS()` joined with `\` and a file name gives a path that `addToFile` can use.
- **Script:** `outFile = getRESULTS()+"\pcm-test-1-out.txt"`, then `addToFile(outFile,…)` calls, as an excerpt from the first of several test scripts
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `addToFile` wrote its lines to the file at this path.
- **Run by:** the maintainer
