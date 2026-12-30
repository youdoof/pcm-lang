# Control flow: evidence

Records behind the **Observed in CALYPSO** statements about `if`, `for`, `repeat`, `selectCase` and `goto`. The scripts wrote each value they read to a file; those lines are left out here. An entry the earlier record lacks says "not recorded". The blanks inside a quoted message are approximate: the pictures of the dialogs show gaps that can't be counted.

A message counts as proof for a line only if it names the line or something in it. The script with `total` and `maxSteps`, which six other excerpts here come from, also drew two messages that name no line: an internal error, whose cause is not known, and the one about a start value, described with `total`.

## `for`, `repeat` and `selectCase` in capitals

- **Claim:** Upper-case `FOR`, `REPEAT` and `SELECTCASE` blocks close and run.
- **Script:** an excerpt from a longer test script:

  ```pcm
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

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v049` read `2`, `v051` read `2` and `v052` read `1`, so each block closed and ran. The selection's two lines warned `Incorrect syntax: 'SELECTCASE 1'. Please replace with 'selectCase ...'.` and `Incorrect syntax: 'ENDSELECT'. Please replace with 'endSelect'.` The `for` and `repeat` lines drew no dialog.
- **Run by:** the maintainer

## `IF … ENDIF` in capitals and a missing `endif`

- **Claim:** An `if` block in capitals is not closed by `ENDIF`, and outside any other block it stops the run.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v053 = 0
  IF true THEN
  v053 = 1
  ENDIF
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `The if condition cannot be calculated without the 'endif' expression.` The run stopped at this dialog. A line before the block had written to a file; the line after `ENDIF`, which should have written too, did not run. Whether the line inside the block ran is not recorded.
- **Run by:** the maintainer

## A condition that is not a Boolean in `if`

- **Claim:** With `if 1 then`, and with one `=` in the condition, neither branch runs, and CALYPSO warns.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v070 = 1
  v071 = 0
  if v070 = 1 then
  v071 = 1
  else
  v071 = 2
  endif
  v072 = 0
  if 1 then
  v072 = 1
  else
  v072 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v071` and `v072` both read `0`, so neither branch ran. The warnings were `Error in if condition: PCM condition  v070 = 1  does not supply a boolean value` and `Error in if condition: PCM condition  1  does not supply a boolean value`.
- **Run by:** the maintainer

## No space between `if` and the bracket

- **Claim:** With `if(1 == 2) then`, the line inside runs although the condition is false.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v179 = 0
  if(1 == 2) then
  v179 = 1
  endif
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-23
- **Result:** `v179` read `1`. The warnings were `Function: if not defined` and `Parameter: endif is not defined.` The second came twice in the whole script, which holds one more `endif`, that of an `if` with a tab after it.
- **Run by:** the maintainer

## A `for` with no `next` inside an `if`

- **Claim:** The rest of the `if` body is skipped and the script goes on after `endif`.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v081 = 0
  if 1 == 1 then
  for v082 = 1 to 2
  v081 = 1
  endif
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `The for loop cannot be calculated without the 'next' expression.` `v081` read `0`: the assignment after the `for` line never ran, and the script went on after `endif`.
- **Run by:** the maintainer

## The end value is read once

- **Claim:** Changing the end value inside the loop does not change the number of passes.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v056 = 3
  v057 = 0
  for v058 = 1 to v056
  v056 = 1
  v057 = v057 + 1
  next v058
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v057` read `3`: three passes ran.
- **Run by:** the maintainer

## Counting down

- **Claim:** A negative step counts down.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v059 = 0
  for v060 = 8 to 2 step -3
  v059 = v059 + 1
  next v060
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v059` read `3`: three passes ran.
- **Run by:** the maintainer

## A start past the end, with a positive step

- **Claim:** The body does not run.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v092 = 0
  for v093 = 5 to 1 step 2
  v092 = v092 + 1
  next v093
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v092` read `0`: no pass ran, with no dialog.
- **Run by:** the maintainer

## A start past the end, with the default step

- **Claim:** The body does not run and later statements are unaffected.
- **Script:** an excerpt from a longer test script:

  ```pcm
  SUM=0
  for i=5 to 1
  SUM=SUM+i
  next i
  S3=0
  for k=1 to 4
  S3=S3+k
  next k
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `S3` read `10`, its full count. In an earlier part of the same script, `SUM` read `0` after the same first loop.
- **Run by:** the maintainer

## The counter after the loop

- **Claim:** After the loop the counter holds the last value it was given.
- **Script:** an excerpt from a longer test script:

  ```pcm
  for v065 = 1 to 3
  next v065
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v065` read `3`, not `4`.
- **Run by:** the maintainer

## A fractional step

- **Claim:** `for foo = 0 to 0.3 step 0.1` runs three times.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v061 = 0
  for v062 = 0 to 0.3 step 0.1
  v061 = v061 + 1
  next v062
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v061` read `3`: three passes ran, not the four that exact decimals give.
- **Run by:** the maintainer

## A value set in the body, and headers with and without spaces

- **Claim:** A value set in the body is still there after `next`, and the loop runs the same with `tt=1` as with `gg = 1`.
- **Script:** an excerpt from a longer test script:

  ```pcm
  SS = 0
  for gg = 1 to 3
  SS = SS + gg
  next gg
  T1 = 0
  for tt=1 to 3
  T1 = T1 + tt
  next tt
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `SS` and `T1` both read `6` after their loops.
- **Run by:** the maintainer

## The counter is read back

- **Claim:** Changing the counter in the body changes the passes.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v063 = 0
  for v064 = 1 to 5
  v063 = v063 + 1
  v064 = v064 + 1
  next v064
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v063` read `3`: three passes ran, not five. The value of `v064` in each pass was not recorded.
- **Run by:** the maintainer

## `to` inside the counter's name

- **Claim:** CALYPSO splits the line inside the name and skips the loop.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v075 = 0
  for total = 1 to 3
  v075 = v075 + 1
  next total
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `Parameter: tal is not defined.` `v075` read `0`: the loop was skipped. The script also drew `Error in 'for' loop: incorrect start value  .`, with a wide gap before the period. It names no loop. The script had other `for` loops, and only the one with `total` ran no pass.
- **Run by:** the maintainer

## `step` inside the end value's name

- **Claim:** CALYPSO splits the line inside the name, and the loop runs once.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v076 = 0
  maxSteps = 3
  for v077 = 1 to maxSteps
  v076 = v076 + 1
  next v077
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** Two warnings: `Parameter: max is not defined.` and `Parameter: s is not defined.` `v076` read `1`: the body ran once.
- **Run by:** the maintainer

## A bare `next`

- **Claim:** A `for` block closed by `next` alone aborts the run.
- **Script:** an excerpt from a longer test script:

  ```pcm
  W1=0
  for ww=1 to 3
  W1=W1+ww
  next
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** A warning, `Parameter: ww is not defined.`, then an error dialog that starts with `Unhandled exception` and aborted **Compute**. The line just before the loop had written to the file; the line just after it did not run. Of two runs with a bare `next`, the later one drew the dialog repeatedly until the run was canceled.
- **Run by:** the maintainer

## Text stuck to `next`

- **Claim:** The loop runs, but the counter is not stored.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v062 = 0
  for v063 = 1 to 2
  v062 = v062 + 1
  nextstep=0
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v062` read `2`: both passes ran. Reading `v063` after the loop warned once, `Parameter: v063 is not defined.`, and gave `9999`.
- **Run by:** the maintainer

## `next` with no open `for`

- **Claim:** CALYPSO reads the line as a parameter name and goes on.
- **Script:** an excerpt from a longer test script:

  ```pcm
  next
  next v083
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `Parameter: next is not defined.` for the first line and `Parameter: next v083 is not defined.` for the second. The script went on after each.
- **Run by:** the maintainer

## Headers without spaces

- **Claim:** `to` and `step` need no space beside a whole number, a round bracket or a minus sign after them.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v128 = 0
  for v127=1to5step2
  v128 = v128 + 1
  next v127
  v120 = 0
  for v118 = (1)to(5)step(2)
  v120 = v120 + 1
  next v118
  v140 = 0
  for v138 = 1 to-1 step-1
  v140 = v140 + 1
  next v138
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-23
- **Result:** `v128`, `v120` and `v140` each read `3`. The same three loops with spaces ran three passes too.
- **Run by:** the maintainer

## A `repeat` with no `until`

- **Claim:** A `repeat` with `until` on the same line and none later stops the run.
- **Script:** an excerpt from a longer test script:

  ```pcm
  repeat v054 = 1 until v054 > 0
  v055 = 1
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `The repeat loop cannot be calculated without the 'until' expression.` The run stopped at this dialog. The lines before the `repeat` had run; none after it did.
- **Run by:** the maintainer

## An `until` condition that is not a Boolean

- **Claim:** With a name that holds `1` after `until`, and with `until = 3`, the loop ends after that pass, with a warning.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v078 = 0
  repeat
  v078 = v078 + 1
  if v078 > 1 then
  v079 = true
  else
  v079 = 1
  endif
  until v079
  v080 = 0
  repeat
  v080 = v080 + 1
  until = 3
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v078` and `v080` both read `1`: each loop ended after its first pass. The warnings were `Error in repeat loop: PCM condition v079 does not supply a boolean value.` and `Error in repeat loop: PCM condition = 3 does not supply a boolean value.` The two loops were in two scripts.
- **Run by:** the maintainer

## A line that starts with a digit

- **Claim:** With a blank the call runs, and CALYPSO rejects the name. Without a blank the call does not run.
- **Script:** `5KM=addToFile(outFile,"T2-01-53|ran")` and `5 KM=addToFile(outFile,"T2-01-54|ran")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** The line without a blank wrote nothing to the file, and no message names it. Some messages of this script name no line, so it is not known whether the line drew one. The line with a blank wrote its text, and CALYPSO warned `Invalid parameter name! 5 KM  ->  0`.
- **Run by:** the maintainer

## A line that starts with a digit, inside a loop

- **Claim:** `5 KM=K*10` assigns nothing.
- **Script:** an excerpt from a longer test script:

  ```pcm
  K=1
  for m=1 to 3
  K=K+m
  5 KM=K*10
  next m
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `K` read `7` after three passes. CALYPSO warned about the name on each pass: `Invalid parameter name! 5 KM  ->  20`, then the same with `40` and `70`. Reading `KM` after the loop warned that it is not defined and gave `9999`.
- **Run by:** the maintainer

## A named label that holds `=`

- **Claim:** `u2i=5:` sets no parameter `u2i`.
- **Script:** `u2i=5:`, then `isParameterDefined("u2i")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `false`: no parameter `u2i` was defined. The first line drew no dialog: the four dialogs of the script each quote text that is not in it.
- **Run by:** the maintainer

## A jump back to a label outside any block

- **Claim:** The lines from the label run again; earlier lines do not.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v084:
  v001 = v001 + 1
  if v001 < 3 then
  goto v084
  endif
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v001` was `0` before. A line after the label that wrote `v001` to a file ran three times and wrote `1`, `2` and `3`. A line before the label that wrote to the same file ran once.
- **Run by:** the maintainer

## A `goto` inside an `if` body

- **Claim:** It skips the lines before the label after it in the same body, and lands there.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v085 = 0
  if 1 == 1 then
  goto v086
  v085 = 1
  v086:
  v085 = v085 + 2
  endif
  v086:
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v085` read `2`: the jump skipped `v085 = 1` and landed on the label in the body, not on the one after `endif`.
- **Run by:** the maintainer

## A `goto` out of a `for` loop

- **Claim:** The counter is left at the last value, though the jump is taken on the first pass.
- **Script:** an excerpt from a longer test script:

  ```pcm
  for v087 = 1 to 3
  goto v088
  next v087
  v088:
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v087` read `3`.
- **Run by:** the maintainer

## A jump back inside a loop body

- **Claim:** It does not repeat the pass at once.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v094 = 0
  for v095 = 1 to 3
  v096:
  v094 = v094 + 1
  if v094 == 1 then
  goto v096
  endif
  next v095
  v096:
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v094` read `3`: the body ran three times in all, not four. No line stood between `endif` and `next`, so the run does not show whether the rest of a pass is skipped.
- **Run by:** the maintainer

## The same jump on the last pass

- **Claim:** It leaves the loop and lands on a label with the same name after it.
- **Script:** an excerpt from a longer test script:

  ```pcm
  v097 = 0
  v098 = 0
  for v099 = 1 to 2
  v100:
  v097 = v097 + 1
  if v097 == 2 then
  goto v100
  endif
  next v099
  v098 = 1
  v100:
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v097` read `2` and `v098` read `0`: the jump left the loop, skipped `v098 = 1` and landed on the label after it.
- **Run by:** the maintainer
