# Why write PCM outside CALYPSO: evidence

Records behind the **Observed in CALYPSO** statements on [Why write PCM outside CALYPSO](/site/content/why.md).

## A number subtracted from a String

- **Claim:** `"a" - 1` gave no number, and the script went on to the next line.
- **Script:** an excerpt from a longer test script: `v038 = "a" - 1`, then a line that wrote `text(v038)` to a result file
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** what the script wrote for `v038` was not a number. The next line ran. The script also drew dialogs that name no line, so whether one of them belongs to this line is not known.
- **Run by:** the maintainer
