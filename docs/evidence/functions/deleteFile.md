# deleteFile: evidence

## Deleting a file that does not exist goes on without a warning that names it

- **Claim:** `deleteFile` on a file that does not exist lets the script continue, and no warning names the call.
- **Script:** excerpt from a longer test script. The first line names a file that was never made. A line after each step wrote to a results file.

  ```pcm
  deleteFile(getRESULTS()+"\coupon-never-created-xyz.txt")
  addToFile(getRESULTS()+"\coupon-src.txt","copy-source-line")
  copyFile(getRESULTS()+"\coupon-src.txt",getRESULTS()+"\coupon-dst.txt")
  deleteFile(getRESULTS()+"\coupon-src.txt")
  deleteFile(getRESULTS()+"\coupon-dst.txt")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** each line after a step wrote its text, so the script went on after every call. The whole script drew 13 dialogs. None names a `deleteFile` call or its file. One of them, `This message is not appropriate for this object`, names no line. Whether the two files were gone afterwards is not recorded.
- **Run by:** the maintainer
