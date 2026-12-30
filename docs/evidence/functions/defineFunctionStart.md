# defineFunctionStart: evidence

## A function shares its parameters

- **Claim:** A function defined in a script reads a parameter set before the call, and a parameter set in the function can be read after the call.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then `text(executeFunctionNamed("FN_A"))` and `text(FN_TMP)`. Then `PRESET=5`, `defineFunctionStart("FN_B")`, `FN_OUT=PRESET+PRESET`, `defineFunctionEnd("FN_OUT")` and `text(executeFunctionNamed("FN_B"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `42` and `42`, then `10`.
- **Run by:** the maintainer

## A second definition replaces the first

- **Claim:** After `FN_A` was defined a second time with another body, the call gave the new value.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then later `defineFunctionStart("FN_A")`, `FN_TMP=100`, `defineFunctionEnd("FN_TMP")` and `text(executeFunctionNamed("FN_A"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `100`, where the first definition had given `42`.
- **Run by:** the maintainer

## A function with no end

- **Claim:** The lines after `defineFunctionStart` do not run, not even those of the next script, until a `defineFunctionEnd` line.
- **Script:** the last lines of one test script, and the first lines of the next. Each script had a line above its excerpt that set `outFile` to the path of the output file.

  ```text
  v065 = 0
  defineFunctionStart("FnA")
  v065 = 1
  addToFile(outFile,"T1-10-02|"+text(v065))

  // the next script
  addToFile(outFile,"T1-11-01|present")
  defineFunctionEnd("v065")
  addToFile(outFile,"T1-11-02|"+text(v065))
  ```

- **Run with:** **Compute**, one script right after the other, on the same idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first two `addToFile` lines wrote nothing. The third wrote `v065`, which was still `0`. No message appeared with the first script, and none is recorded for the second.
- **Run by:** the maintainer
