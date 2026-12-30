# Getting started: evidence

Records behind the **Observed in CALYPSO** statements on [Getting started](/site/content/getting-started.md).

## A block that CALYPSO could not close

- **Claim:** An `if` block in capitals that `ENDIF` did not close drew the missing-`endif` warning and stopped the script, after the lines before the block had run.
- **Script:** an excerpt from a longer test script, without the lines that wrote to a result file:

  ```pcm
  v053 = 0
  IF true THEN
  v053 = 1
  ENDIF
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `The if condition cannot be calculated without the 'endif' expression.` The script stopped at this dialog. A line before the block had written to a file; a line after `ENDIF`, which should have written too, did not run.
- **Run by:** the maintainer
