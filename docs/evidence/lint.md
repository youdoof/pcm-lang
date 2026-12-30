# Evidence for the linter guide

The records behind the [linter guide](../lint.md), in the form that the [README](README.md) describes. They follow the order of the guide.

The records are moving here from the guide. Until the record of a check is here, its section in the guide says how it was run.

## Two lines with only a line feed between them

- **Claim:** Two assignments with only a line feed between them run as one statement. With a carriage return and two line feeds between them, they run as two.
- **Script:** excerpt from a longer test script, which wrote two files and ran each with `runPCMFile`. All four parameters were set to 0 before.

  ```text
  addToFile(crFile,"v056 "+chr(61)+" 1"+chr(13)+chr(10)+"v057 "+chr(61)+" 2")
  addToFile(lfFile,"v058 "+chr(61)+" 1"+chr(10)+"v059 "+chr(61)+" 2")
  v060 = runPCMFile(crFile)
  v061 = runPCMFile(lfFile)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** After the first file, `v056` was `1` and `v057` was `2`. After the second, `v058` held something that is not a Number, and `v059` was still `0`. Both calls returned `0`, and no message appeared. The first file, read afterwards, held a carriage return and two line feeds between the lines.
- **Run by:** the maintainer

## Pasted lines with only a line feed between them

- **Claim:** Lines pasted with only a line feed between them run as one statement too.
- **Script:** `v = 1`, a line feed and `w = 2`. How the text was put on the clipboard is not recorded.
- **Run with:** pasted into the editor and run with **Compute**. The measurement plan is not recorded.
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-18
- **Result:** the same as with the file: one statement, and `v` got a value that is not a Number
- **Run by:** the maintainer

## An `if` block in capitals

- **Claim:** `ENDIF` does not close an `IF` block, and the run stops at the block.
- **Script:** excerpt from a longer test script. The line before the excerpt wrote to a file, and so did the line after it.

  ```text
  v053 = 0
  IF true THEN
  v053 = 1
  ENDIF
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The line before was written. Then the warning `The if condition cannot be calculated without the 'endif' expression.` appeared, and the run stopped. The line after was never written.
- **Run by:** the maintainer

## `repeat` and `until` on one line

- **Claim:** A `repeat` with `until` on the same line and no later `until` stops the run.
- **Script:** excerpt from a longer test script, outside any block. The line before the excerpt wrote to a file, and so did the line after it.

  ```text
  repeat v054 = 1 until v054 > 0
  v055 = 1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The line before was written. Then the warning `The repeat loop cannot be calculated without the 'until' expression.` appeared, and the run stopped. The line after was never written.
- **Run by:** the maintainer

## A `for` with no `next` inside an `if`

- **Claim:** CALYPSO skips the rest of the `if` and goes on after `endif`.
- **Script:** excerpt from a longer test script

  ```text
  v081 = 0
  if 1 == 1 then
  for v082 = 1 to 2
  v081 = 1
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warning `The for loop cannot be calculated without the 'next' expression.` The line after `endif` ran and showed that `v081` was still `0`.
- **Run by:** the maintainer

## `for`, `repeat` and `selectCase` in capitals

- **Claim:** `FOR`, `REPEAT` and `SELECTCASE` blocks close and run. The `SELECTCASE` and `ENDSELECT` lines each give a warning.
- **Script:** excerpt from a longer test script

  ```text
  v049 = 0
  FOR v050 = 1 to 2
  v049 = v049 + 1
  NEXT v050

  v051 = 0
  REPEAT
  v051 = v051 + 1
  UNTIL v051 >= 2

  v052 = 0
  SELECTCASE 1
  case 1
  v052 = 1
  ENDSELECT
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v049` was `2`, `v051` was `2` and `v052` was `1`. The last block gave two warnings, `Incorrect syntax: 'SELECTCASE 1'. Please replace with 'selectCase ...'.` and `Incorrect syntax: 'ENDSELECT'. Please replace with 'endSelect'.` The other two blocks gave none.
- **Run by:** the maintainer

## A bare `next`

- **Claim:** A `for` loop closed by `next` alone loses its index, and the run stops with an error.
- **Script:** excerpt from a longer test script. This loop ran in the second of two runs. The loop of the first one is not recorded in full.

  ```text
  W1=0
  for ww=1 to 3
  W1=W1+ww
  next
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** In the first run, a warning said that the index was not defined. Then an error dialog reported an unhandled exception and the whole run stopped, so the lines after the loop did not run. The second run gave the warning `Parameter: ww is not defined.` and an error dialog that starts with `Unhandled exception`. A dialog came back again and again until the run was canceled, and the line after the loop was never written.
- **Run by:** the maintainer

## Text stuck to `next`

- **Claim:** `nextstep=0` closes a `for` loop. All passes run, and the index is not defined after the loop.
- **Script:** excerpt from a longer test script

  ```text
  v062 = 0
  for v063 = 1 to 2
  v062 = v062 + 1
  nextstep=0
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v062` was `2`. Reading `v063` with `text` gave the warning `Parameter: v063 is not defined.` once, and the value `9999`. The run went on.
- **Run by:** the maintainer

## A name that starts with `next`, outside a loop

- **Claim:** `nextstep=0` outside any block gives no warning, and the script goes on.
- **Script:** `nextstep=0`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** No warning. The next line ran.
- **Run by:** the maintainer

## A start above the end, without a step

- **Claim:** The lines in the loop do not run, and the script goes on after `next`.
- **Script:** excerpt from a longer test script

  ```text
  SUM=0
  for i=5 to 1
  SUM=SUM+i
  next i
  S2=0
  for j=1 to 4
  S2=S2+j
  next j
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `SUM` was still `0`, and `S2` was `10`.
- **Run by:** the maintainer

## A start above the end, with a positive step

- **Claim:** The lines in the loop do not run.
- **Script:** excerpt from a longer test script

  ```text
  v092 = 0
  for v093 = 5 to 1 step 2
  v092 = v092 + 1
  next v093
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v092` was still `0`, with no message.
- **Run by:** the maintainer

## Counting down

- **Claim:** `for v060 = 8 to 2 step -3` runs three passes.
- **Script:** excerpt from a longer test script

  ```text
  v059 = 0
  for v060 = 8 to 2 step -3
  v059 = v059 + 1
  next v060
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v059` was `3`.
- **Run by:** the maintainer

## `next` with no `for`

- **Claim:** Outside any block, CALYPSO reads the line as the name of a parameter, warns, and goes on.
- **Script:** `next`, and later `next v083`, as an excerpt from a longer test script. A line that wrote to a file followed each.
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warnings `Parameter: next is not defined.` and `Parameter: next v083 is not defined.` Both lines that followed ran.
- **Run by:** the maintainer

## An index that changes in the loop

- **Claim:** A line that adds 1 to the index makes `for v064 = 1 to 5` run three times.
- **Script:** excerpt from a longer test script

  ```text
  v063 = 0
  for v064 = 1 to 5
  v063 = v063 + 1
  v064 = v064 + 1
  next v064
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v063` was `3`.
- **Run by:** the maintainer

## Two loops with the same index

- **Claim:** An inner loop with the outer loop's index makes the outer loop end early.
- **Script:** excerpt from a longer test script

  ```text
  v066 = 0
  for v067 = 1 to 2
  for v067 = 1 to 3
  next v067
  v066 = v066 + 1
  next v067
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v066` was `1`, so the outer loop ran once.
- **Run by:** the maintainer

## `for` line cut inside a name

- **Claim:** CALYPSO cuts a `for` line at the `to` inside the index's name, and at the `step` inside the end value's name.
- **Script:** excerpt from a longer test script

  ```text
  v075 = 0
  for total = 1 to 3
  v075 = v075 + 1
  next total

  v076 = 0
  maxSteps = 3
  for v077 = 1 to maxSteps
  v076 = v076 + 1
  next v077
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first loop warned `Parameter: tal is not defined.` and `Error in 'for' loop: incorrect start value  .` (with a gap before the period, as shown), and `v075` was still `0`. The second warned `Parameter: max is not defined.` and `Parameter: s is not defined.`, and `v076` was `1`.
- **Run by:** the maintainer

## `for` line without spaces

- **Claim:** CALYPSO reads `to` and `step` with no space beside a whole number, a round bracket, or a following minus sign.
- **Script:** excerpt from a longer test script. Each of the counters `v128`, `v120` and `v140` was set to 0 before its loop. The same loops with spaces ran beside them, as `for v127 = 1 to 5 step 2`, `for v118 = 1 to 5 step 2` and `for v138 = 1 to -1 step -1`.

  ```text
  for v127=1to5step2
  v128 = v128 + 1
  next v127

  for v118 = (1)to(5)step(2)
  v120 = v120 + 1
  next v118

  for v138 = 1 to-1 step-1
  v140 = v140 + 1
  next v138
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `v128`, `v120` and `v140` were `3`. The loops with spaces ran three passes too.
- **Run by:** the maintainer

## `if` with nothing before the operator

- **Claim:** `if > 0 then` gives no warning, and the lines after `else` run.
- **Script:** excerpt from a longer test script

  ```text
  v055 = 0
  if > 0 then
  v055 = 1
  else
  v055 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v055` was `2`, with no message.
- **Run by:** the maintainer

## `until` with nothing before the equals sign

- **Claim:** `until = 3` inside a `repeat` gives a warning, and the loop ends after one pass.
- **Script:** excerpt from a longer test script

  ```text
  v080 = 0
  repeat
  v080 = v080 + 1
  until = 3
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warning `Error in repeat loop: PCM condition = 3 does not supply a boolean value.` once. `v080` was `1`.
- **Run by:** the maintainer

## Text after `else`

- **Claim:** The text after `else` on the same line does not run.
- **Script:** excerpt from a longer test script

  ```text
  v039 = 7
  if 1 == 0 then
  v039 = 1
  else v039 = 0
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v039` was still `7`, with no message.
- **Run by:** the maintainer

## A `case` after `caseElse`

- **Claim:** A `case` line after `caseElse` is read as the name of a parameter, and the line below it runs together with the lines of `caseElse`.
- **Script:** excerpt from a longer test script

  ```text
  v046 = 0
  v047 = 0
  selectCase 1
  caseElse
  v046 = 1
  case 2
  v047 = 2
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warning `Parameter: case 2 is not defined.` `v046` was `1` and `v047` was `2`.
- **Run by:** the maintainer
