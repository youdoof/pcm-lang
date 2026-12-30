# deleteFile: evidence

## Deleting a file that does not exist draws no warning

- **Claim:** `deleteFile` on a file that does not exist draws no warning, and the run continues.
- **Script:** not recorded. The run created an output file with `addToFile`, copied it with `copyFile`, and called `deleteFile` on a file that had never been created. At the end it called `deleteFile` on the output file and on its copy.
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** no warning, and the run continued. The closing calls on the two existing files returned normally too. Whether those files were gone afterwards is not recorded.
- **Run by:** the maintainer
