# calculatePointOnHelix: evidence

## The manual's spelling is not defined

- **Claim:** A call of `calculatePointOnHelx` warns that the function is not defined.
- **Script:** excerpt from a longer test script. `outFile` is the path of the results file.

  ```text
  v034 = calculatePointOnHelx(1,2,3,4,5)
  addToFile(outFile,"T1-01-30|["+text(v034)+"]")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Function: calculatePointOnHelx not defined`. Reading `v034` warned that it is not defined, and `[9999]` was written to the file.
- **Run by:** the maintainer
