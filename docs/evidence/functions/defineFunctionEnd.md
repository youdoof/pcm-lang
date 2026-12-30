# defineFunctionEnd: evidence

## An end inside an `if`

- **Claim:** `defineFunctionEnd` inside an `if` does not close the function.
- **Script:**

  ```text
  v090 = 0
  defineFunctionStart("FnB")
  if 1 == 1 then
  defineFunctionEnd(0)
  endif
  v090 = 7
  addToFile(…)

  // the next script
  addToFile(…)
  defineFunctionEnd("v091")
  addToFile(…)
  ```

- **Run with:** **Compute**, one script right after the other, on the same idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first two `addToFile` lines wrote nothing. The third wrote `v090`, which was still `0`. No message appeared.
- **Run by:** the maintainer

## The name without quotes

- **Claim:** A function that ends with `defineFunctionEnd(v147)` returns the right value, and a warning says that `v147` is not defined.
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
- **Result:** Both returned `10`. Two warnings came up: `Parameter: v147 is not defined.` and `Parameter: v148 is not defined.`
- **Run by:** the maintainer
