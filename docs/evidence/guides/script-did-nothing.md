# My script did nothing: evidence

The runs behind the **Observed in CALYPSO** statement in this checklist.

## A parameter that has no value

- **Claim:** Reading a parameter that has no value draws a warning and gives `9999`.
- **Script:** `v025 = nosuch(1)`, then `text(v025)`, as an excerpt from a longer test script. There is no function `nosuch`, so `v025` got no value.
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** The assignment warned `Function: nosuch not defined`. The read warned `Parameter: v025 is not defined.` and gave `9999`.
- **Run by:** the maintainer

## A single `=` in an `if` condition

- **Claim:** An `if` whose condition has a single `=` runs neither branch and draws a warning.
- **Script:** the lines below, as an excerpt from a longer test script

  <!-- docscheck-expect: 3: error [single-equals-in-condition] -->

  ```pcm
  v070 = 1
  v071 = 0
  if v070 = 1 then
  v071 = 1
  else
  v071 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v071` was still `0`. CALYPSO warned `Error in if condition:` and `PCM condition  v070 = 1  does not supply a boolean value`.
- **Run by:** the maintainer
