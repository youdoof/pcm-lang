# runPCMFile: evidence

## A file sets parameters and the call gives 0

- **Claim:** `runPCMFile` runs the lines of a file, the parameters they set are there after the call, and the call gives `0`.
- **Script:** excerpt from a longer test script. `v056` and `v057` were set to 0 before.

  ```text
  addToFile(crFile,"v056 "+chr(61)+" 1"+chr(13)+chr(10)+"v057 "+chr(61)+" 2")
  v060 = runPCMFile(crFile)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v056` was `1`, `v057` was `2` and `v060` was `0`. No message appeared. The file, read afterwards, held a carriage return and two line feeds between the lines.
- **Run by:** the maintainer

## With only a line feed, the second line did not run

- **Claim:** In a file with only a line feed between two assignments, the second was not set, and the call still gave `0`.
- **Script:** excerpt from a longer test script. `v058` and `v059` were set to 0 before.

  ```text
  addToFile(lfFile,"v058 "+chr(61)+" 1"+chr(10)+"v059 "+chr(61)+" 2")
  v061 = runPCMFile(lfFile)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v058` held something that is not a Number, `v059` was still `0` and `v061` was `0`. No message appeared.
- **Run by:** the maintainer
