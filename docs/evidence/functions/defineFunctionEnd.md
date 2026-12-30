# defineFunctionEnd: evidence

## An end inside an `if`

- **Claim:** `defineFunctionEnd` inside an `if` does not close the function.
- **Script:** the last lines of one test script, and the first lines of the next. Each script had a line above its excerpt that set `outFile` to the path of the output file.

  ```text
  v090 = 0
  defineFunctionStart("FnB")
  if 1 == 1 then
  defineFunctionEnd(0)
  endif
  v090 = 7
  addToFile(outFile,"T2-11-02|"+text(v090))

  // the next script
  addToFile(outFile,"T2-12-01|present")
  defineFunctionEnd("v091")
  addToFile(outFile,"T2-12-02|"+text(v090))
  ```

- **Run with:** **Compute**, one script right after the other, on the same idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first two `addToFile` lines wrote nothing. The third wrote `v090`, which was still `0`. No message appeared.
- **Run by:** the maintainer

## The name without quotes

- **Claim:** Two functions that ended with a name without quotes returned the right value, and a warning came up for each of the two names.
- **Script:**

  ```text
  defineFunctionStart("FnA")
  v147 = 5
  v147 = v147 * 2
  defineFunctionEnd(v147)
  defineFunctionStart("FnB")
      v148 = 5
      v148 = v148 * 2
  defineFunctionEnd(v148)
  v149 = executeFunctionNamed("FnA")
  v150 = executeFunctionNamed("FnB")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Both returned `10`. Two warnings came up: `Parameter: v147 is not defined.` and `Parameter: v148 is not defined.` They name no line, and their cause was not looked into.
- **Run by:** the maintainer

## The name in quotes

- **Claim:** A function that ends with a name in quotes returns the value of that parameter.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then `text(executeFunctionNamed("FN_A"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `42`. No warning of the script named `FN_TMP`.
- **Run by:** the maintainer
