# Evidence for the linter guide

The records behind the [linter guide](../lint.md), in the form that the [README](README.md) describes. They follow the order of the guide.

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
- **Result:** After the first file, `v056` was `1` and `v057` was `2`. After the second, `v058` held something that is not a *Number*, and `v059` was still `0`. Both calls returned `0`, and no message appeared. The first file, read afterwards, held a carriage return and two line feeds between the lines.
- **Run by:** the maintainer

## Pasted lines with only a line feed between them

- **Claim:** Lines pasted with only a line feed between them run as one statement too.
- **Script:** `v = 1`, a line feed and `w = 2`. How the text was put on the clipboard is not recorded.
- **Run with:** pasted into the editor and run with **Compute**. The measurement plan is not recorded.
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-18
- **Result:** the same as with the file: one statement, and `v` got a value that is not a *Number*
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

- **Claim:** After `nextstep=0` outside any block, the script goes on, and no warning names the line.
- **Script:** `nextstep=0`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** The next line ran. No message of the script names `nextstep`. Two of its messages name no line at all.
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
- **Result:** `v075` was still `0`, with the warning `Parameter: tal is not defined.` `v076` was `1`, with the warnings `Parameter: max is not defined.` and `Parameter: s is not defined.` The script also gave the warning `Error in 'for' loop: incorrect start value  .` (with a gap before the period, as shown). It names no loop. The script had other `for` loops, and only the one with `total` ran no pass.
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

- **Claim:** With `if > 0 then`, the lines after `else` run, and no warning names the line.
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
- **Result:** `v055` was `2`. No message names this line. One internal error in the same script names no line, so what caused it is not known.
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
- **Result:** `v039` was still `7`. No message names this line. Another warning in the same script, `Parameter:  is not defined.` with a gap where the name belongs, names no line.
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
- **Result:** the warning `Parameter: case 2 is not defined.` `v046` was `1` and `v047` was `2`. The same script also gave the warning `The selectCase condition cannot be calculated without the expression 'case ...'`, which does not say which `selectCase` it means.
- **Run by:** the maintainer

## A `case` comparison with no `is`

- **Claim:** `case >= 5` does not match 7 and gives a warning. `case is >= 5` matches.
- **Script:** excerpt from a longer test script

  ```text
  v042 = 0
  selectCase 7
  case >= 5
  v042 = 1
  endSelect

  v043 = 0
  selectCase 7
  case is >= 5
  v043 = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v042` was still `0`, with the warning `'case  >= 5' has been used incorrectly.` (with a gap after `case`, as shown). `v043` was `1`. The same script also gave the warning `The selectCase condition cannot be calculated without the expression 'case ...'`. That one does not say which `selectCase` it means.
- **Run by:** the maintainer

## An equals sign in a quoted `case` value

- **Claim:** `case "a=b"` does not match the *String* `"a=b"` and gives a warning.
- **Script:** excerpt from a longer test script

  ```text
  r4b = 0
  selectCase "a=b"
  case "a=b"
  r4b = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `r4b` was still `0`, with the warning `'case  "a=b"' has been used incorrectly.`
- **Run by:** the maintainer

## A comma in a quoted `case` value

- **Claim:** `case "a,b"` does not match the *String* `"a,b"`, and CALYPSO warns about the parts on both sides of the comma.
- **Script:** excerpt from a longer test script

  ```text
  v044 = 0
  selectCase "a,b"
  case "a,b"
  v044 = 1
  endSelect

  v045 = 0
  selectCase "ab"
  case "ab"
  v045 = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v044` was still `0`, with the warnings `Second exclamation mark missed at:  a` and `Parameter: b" is not defined.` They do not say whether the `selectCase` line or the `case` line was cut. The script also gave `Second exclamation mark missed at:  [End of Line]`, which names no line. `v045` was `1`.
- **Run by:** the maintainer

## Block words as parameter names

- **Claim:** Outside any block, `until = 3` stores 3, and `case`, `caseElse`, `else`, `endif`, `endSelect`, `next` and `then` each store 1.
- **Script:** excerpt from a longer test script. After each line, another one wrote the value to a file.

  ```text
  case = 1
  until = 3
  else = 1
  endif = 1
  then = 1
  caseElse = 1
  endSelect = 1
  next = 1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `until` was `3` and the other seven were `1`, with no message.
- **Run by:** the maintainer

## `ELSE` in capitals

- **Claim:** `ELSE` starts no branch. The lines below it run as part of the first branch.
- **Script:** excerpt from a longer test script

  ```text
  v040 = 0
  if 1 == 1 then
  v040 = 1
  ELSE
  v040 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v040` was `2`, with the warning `Parameter: ELSE is not defined.`
- **Run by:** the maintainer

## `Then` with a capital

- **Claim:** With a true condition, `if 1 == 1 Then` runs its lines.
- **Script:** excerpt from a longer test script

  ```text
  v041 = 0
  if 1 == 1 Then
  v041 = 1
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v041` was `1`. No message names this line. Another warning in the same script, `Parameter:  is not defined.` with a gap where the name belongs, names no line. What caused it is not known.
- **Run by:** the maintainer

## A label with an equals sign in it

- **Claim:** `u2i=5:` does not set a parameter `u2i`.
- **Script:** `u2i=5:`, then `isParameterDefined("u2i")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `false`, with no message.
- **Run by:** the maintainer

## A line that starts with a digit

- **Claim:** `5KM=…`, without a blank, does not run its value, and no warning names the line. With a blank, `5 KM=…` runs its value and gives a warning.
- **Script:** `5KM=addToFile(outFile,"T2-01-53|ran")`, then `5 KM=addToFile(outFile,"T2-01-54|ran")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first line wrote nothing to the file. No message names it, but several messages of the script name no line. The second line wrote its text, with the warning `Invalid parameter name! 5 KM  ->  0`.
- **Run by:** the maintainer

## A `goto` inside an `if`

- **Claim:** It lands on the label after it in the same `if`, not on the same label after `endif`.
- **Script:** excerpt from a longer test script

  ```text
  v085 = 0
  if 1 == 1 then
  goto v086
  v085 = 1
  v086:
  v085 = v085 + 2
  endif
  v086:
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v085` was `2`, so `v085 = 1` was skipped and the line after the first label ran.
- **Run by:** the maintainer

## A `goto` back to an earlier label

- **Claim:** The lines from the label run again. The lines above the label do not.
- **Script:** excerpt from a longer test script. A line above the label wrote to a file. A line between `v001 = v001 + 1` and the `if` wrote `v001` to it. An earlier script had set `v001` to 0.

  ```text
  v084:
  v001 = v001 + 1
  if v001 < 3 then
  goto v084
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The line above the label wrote once. The line after it wrote `1`, `2` and `3`. Then the script went on after `endif`.
- **Run by:** the maintainer

## A `goto` out of a `for`

- **Claim:** After a jump on the first pass, the index has the end value.
- **Script:** excerpt from a longer test script

  ```text
  for v087 = 1 to 3
  goto v088
  next v087
  v088:
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The line after the label ran, and `v087` was `3`.
- **Run by:** the maintainer

## A `goto` back inside a `for`

- **Claim:** A jump back to a label at the top of the loop does not run the lines again in the same pass.
- **Script:** excerpt from a longer test script

  ```text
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

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v094` was `3`, so the lines ran three times in all, not four. No line stood between `endif` and `next`, so the run does not show whether the rest of a pass is skipped.
- **Run by:** the maintainer

## A `goto` back on the last pass

- **Claim:** The jump leaves the loop and lands on a label with the same name after it.
- **Script:** excerpt from a longer test script

  ```text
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

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v097` was `2` and `v098` was still `0`, so the line between the loop and the second label was skipped.
- **Run by:** the maintainer

## A function with no end

- **Claim:** The lines after `defineFunctionStart` do not run, not even those of the next script, until a `defineFunctionEnd` line.
- **Script:** the last lines of one test script, and the first lines of the next. Each script had a line above its excerpt that set `outFile` to the path of the output file.

  ```text
  v065 = 0
  defineFunctionStart("FnA")
  v065 = 1
  addToFile(outFile,"T1-10-02|"+text(v065))
  ```

  ```text
  addToFile(outFile,"T1-11-01|present")
  defineFunctionEnd("v065")
  addToFile(outFile,"T1-11-02|"+text(v065))
  ```

- **Run with:** **Compute**, one script right after the other, on the same idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first two `addToFile` lines wrote nothing. The third wrote `v065`, which was still `0`. No message appeared with the first script, and none is recorded for the second.
- **Run by:** the maintainer

## A function end inside an `if`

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
  ```

  ```text
  addToFile(outFile,"T2-12-01|present")
  defineFunctionEnd("v091")
  addToFile(outFile,"T2-12-02|"+text(v090))
  ```

- **Run with:** **Compute**, one script right after the other, on the same idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first two `addToFile` lines wrote nothing. The third wrote `v090`, which was still `0`. No message appeared.
- **Run by:** the maintainer

## A function end after an `if`

- **Claim:** With `defineFunctionEnd` after `endif`, the function closes and the lines below run.
- **Script:** excerpt from a longer test script

  ```text
  v089 = 0
  defineFunctionStart("FnA")
  if 1 == 1 then
  endif
  defineFunctionEnd(0)
  v089 = 7
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v089` was `7`, with no message.
- **Run by:** the maintainer

## A value that starts with digits and goes on with letters

- **Claim:** An assignment of `2offset` stores `2`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v008 = 2offset
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v008` was `2`.
- **Run by:** the maintainer

## A target with a blank, in a loop

- **Claim:** `5 KM=K*10` works out its value, warns and stores nothing.
- **Script:** excerpt from a longer test script

  ```text
  K=1
  for m=1 to 3
  K=K+m
  5 KM=K*10
  next m
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** The script held these lines twice, with the same result. Each of the three passes brought up `Invalid parameter name!` with `5 KM   ->   20`, then `40`, then `70`. `K` ended at `7`. Reading `KM` afterwards warned `Parameter: KM is not defined.` and gave `9999`.
- **Run by:** the maintainer

## A comparison or a second equals sign on a line of its own

- **Claim:** A comparison on a line of its own changes nothing, and `v005 = v006 = 3` stores something that is not a *Number*.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v001 = 1
  v001 == 2
  v002 = 5
  v002 >= 1
  v005 = 1
  v006 = 2
  v005 = v006 = 3
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v001` was `1` and `v002` was `5`. `v005` held a description of an internal object and `v006` was `2`. No warning named these lines.
- **Run by:** the maintainer

## Two slashes inside quotes

- **Claim:** `"A//B"` stores an empty *String*, with a warning about a missing quotation mark.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v023 = "A//B"
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v023` was empty, with length `0`. A warning said `Second exclamation mark missed at:  A`. An internal error came up just before it. The record does not say which line caused that one.
- **Run by:** the maintainer

## A String with no closing quote

- **Claim:** The *String* loses its last character, after a warning.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v021 = "Trial plate
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v021` was `Trial plat`. The warning `Second exclamation mark missed at:  Trial plate` came up twice.
- **Run by:** the maintainer

## A lone quotation mark

- **Claim:** The parameter reads as `9999`, with no warning that it is not defined.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v022 = "
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v022` read as `9999`, and no warning said that it is not defined. A warning `Second exclamation mark missed at:  [End of Line]` and an internal error came up before the next line that names itself. That they came from this line is a conclusion from their order.
- **Run by:** the maintainer

## An `if` with one equals sign

- **Claim:** Neither branch runs, and CALYPSO warns.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v070 = 1
  v071 = 0
  if v070 = 1 then
  v071 = 1
  else
  v071 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v071` was `0`. The warning said `Error in if condition: PCM condition  v070 = 1  does not supply a boolean value`.
- **Run by:** the maintainer

## An `if` with a Number as its condition

- **Claim:** Neither branch of `if 1 then` runs, and CALYPSO warns.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v072 = 0
  if 1 then
  v072 = 1
  else
  v072 = 2
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v072` was `0`. The warning said `Error in if condition: PCM condition  1  does not supply a boolean value`.
- **Run by:** the maintainer

## An `until` with a parameter that holds a Number

- **Claim:** The loop ends after one pass, with a warning.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v078 = 0
  repeat
  v078 = v078 + 1
  if v078 > 1 then
  v079 = true
  else
  v079 = 1
  endif
  until v079
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v078` was `1`. The warning said `Error in repeat loop: PCM condition v079 does not supply a boolean value.`
- **Run by:** the maintainer

## An index with decimals

- **Claim:** Reading with a fractional index gives the element at the next lower whole number.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v015[2] = 7
  v015[-1] = 4
  v016 = v015[2.9]
  v018 = v015[-0.5]
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v016` was `7` and `v018` was `4`. No warning named `v015`. Internal errors came up in this part of the script, and none names these lines.
- **Run by:** the maintainer

## Nothing after the equals sign

- **Claim:** The line gives no value to a parameter that had none before.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v007 =
  text(v007 == "")
  text(len(v007))
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** Reading `v007` warned `Parameter: v007 is not defined.` `v007 == ""` gave `false`, and `len(v007)` gave `9999`. The value of `v007` itself was not written down.
- **Run by:** the maintainer

## A value that starts with an operator

- **Claim:** `v005 = * 3` stores `0`.
- **Script:** excerpt from a longer test script. The value was then written to a file.

  ```text
  v005 = * 3
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v005` was `0`. Warnings with no name in them and internal errors came up in this part of the script. The record does not say which lines caused them.
- **Run by:** the maintainer

## Names with a dollar sign, a colon and a comma

- **Claim:** `u1c$d`, `u1e:f` and `u1g,5` each read back the value stored under that name.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  u1c$d = 3
  u1e:f = 3
  u1g,5 = 3
  r1c = u1c$d
  r1e = u1e:f
  r1g = u1g,5
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `r1c`, `r1e` and `r1g` were `3`. No warning named these lines.
- **Run by:** the maintainer

## A plus against the equals sign

- **Claim:** `v049 += 1` leaves `v049` as it was, with a warning.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v049 = 5
  v049 += 1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v049` was `5`. The warning said `Invalid parameter name!` and `v049 +   ->   1`.
- **Run by:** the maintainer

## A plus between the name and the equals sign

- **Claim:** `v022+= 1` makes no parameter called `v022+`.
- **Script:** excerpt from a longer test script. The value was then written to a file.

  ```text
  v022+= 1
  isParameterDefined("v022+")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `false`. No warning named the line. The value of `v022` was not read.
- **Run by:** the maintainer

## Operators written together

- **Claim:** `=*2`, `=<1` and `2*-1` do not store what they seem to say.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v020 = 5
  v020 =*2
  v021 = 5
  v021 =<1
  v031 = 2*-1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v020` was `0`, `v021` was `true`, and `v031` held a description of an internal object.
- **Run by:** the maintainer

## A minus after an operator

- **Claim:** `2 * -1` stores `19997` and `2>=-1` stores `9999`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v029 = 2 * -1
  v030 = 2>=-1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v029` was `19997` and `v030` was `9999`. Warnings with no name in them and internal errors came up in this part of the script. The record does not say which lines caused them.
- **Run by:** the maintainer

## A plus in front of a value

- **Claim:** A plus at the start of a value changes nothing.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v050 = 5
  v050 =+1
  v051 = 5
  v051 = +1
  v052 = 5
  v052 = + 1
  v053 = 4
  v054 = 5
  v054 = +v053
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v050`, `v051` and `v052` were `1`, and `v054` was `4`.
- **Run by:** the maintainer

## A number with a comma

- **Claim:** The line warns and stores nothing.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v020 = 12,5
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** A warning said `The number 12,5 contains a comma instead of a decimal point`. Reading `v020` warned `Parameter: v020 is not defined.` and gave `9999`.
- **Run by:** the maintainer

## A missing closing parenthesis

- **Claim:** `1 + (2` warns about the bracket and stores `9999`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v042 = 1 + (2
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Second bracket missed at:  (2`, and `v042` read back as `9999`. Internal errors came up in this script. None of them names a line.
- **Run by:** the maintainer

## An opening parenthesis in quotes

- **Claim:** A `(` in a quoted *String* inside a call leaves the call without a value.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v047 = len("a(b")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warnings `Second bracket missed at:  ("a(b")` and `Parameter: v047 is not defined.`, and `v047` read back as `9999`.
- **Run by:** the maintainer

## A closing bracket in quotes

- **Claim:** A `)` or `]` in a quoted *String* inside a call does not cut the *String*.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v046 = len("a)")
  v048 = len("a]")
  message("a)")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v046` and `v048` were `2`, and the message window showed `a)`. The warning `Second exclamation mark missed at:  )` came up twice in this script. Which line raised which warning is not recorded.
- **Run by:** the maintainer

## Comparisons and arithmetic without parentheses

- **Claim:** On these lines, CALYPSO does not work out each side of a comparison, `and` or `or` first. In `0 + 1 > 0`, the sum comes first.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v008 = 1 == 1 or 2 == 3
  v009 = 0 + 1 > 0
  v036 = 1 > 2 and 2 > 1
  v037 = 1 > 0 + 1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v008` was `false`, `v009` was `true`, and `v036` and `v037` were `9999`. Internal errors came up in this script. None of them names a line.
- **Run by:** the maintainer

## A sum in a case line

- **Claim:** `case 1 to v073 - 1` and `case u4a + 1` warn and do not match, although the tested value fits.
- **Script:** excerpts from two longer test scripts, one for each `selectCase`. Each value was then written to a file.

  ```text
  v073 = 5
  v074 = 0
  selectCase 2
  case 1 to v073 - 1
  v074 = 1
  endSelect
  u4a = 2
  r4a = 0
  selectCase 3
  case u4a + 1
  r4a = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v074` and `r4a` stayed `0`. The warnings `'case  1 to v073 - 1' has been used incorrectly.` and `'case  u4a + 1' has been used incorrectly.` came up.
- **Run by:** the maintainer

## `not` after another operator

- **Claim:** The line stores `9999`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v032 = true and not false
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v032` was `9999`. Warnings with no name in them and internal errors came up in this script. None of them names a line.
- **Run by:** the maintainer

## `not` before a comparison

- **Claim:** `not 1 > 2` stores `9999`, not `true`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v033 = not 1 > 2
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v033` was `9999`. Internal errors came up in this script. None of them names a line.
- **Run by:** the maintainer

## `and` without a space before it

- **Claim:** The line warns about a bracket and stores `9999`.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v035 = (1>0)and(2>0)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Second bracket missed at:  (2>0`, and `v035` read back as `9999`. Internal errors came up in this script. None of them names a line.
- **Run by:** the maintainer

## Two indexes on one name

- **Claim:** `v044[1][2]` warns when it is written and when it is read, and still gives back the value.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v044[1][2] = 5
  v045 = v044[1][2]
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warnings `Second bracket missed at:  [2` and `Parameter: v044[1] is not defined.`, each twice, and `v045` was `5`.
- **Run by:** the maintainer

## An index after a call

- **Claim:** The index after the call changes nothing that can be seen.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v043 = max(1,2)[1]
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Second bracket missed at:  [1`, and `v043` was `2`.
- **Run by:** the maintainer

## Strings in a calculation

- **Claim:** `-` and a leading `+` do not turn a quoted *String* into a *Number*, and `+` joins.
- **Script:** excerpts from two longer test scripts. Each value was then written to a file.

  ```text
  v010 = "5" + 1
  v038 = "a" - 1
  r5 = +"5"
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v010` was `51`. For `v038`, the file held the name of an internal object, not a *Number*. `r5` was `0.05`. No warning named these lines. Internal errors came up in the script that held `v010` and `v038`, and none of them names a line.
- **Run by:** the maintainer

## Numbers written with an exponent or a leading point

- **Claim:** `.5` and `1e-5` in a sum, and `1e+5` alone, give another value than the one written. `.5` and `1e-5` alone, `1e5` in a sum, and `1e-5` as a `case` value are read as written.
- **Script:** excerpts from two longer test scripts. Each value was then written to a file.

  ```text
  v023 = .5 + 1
  v024 = .5
  v025 = 1e-5 + 1
  v026 = 1e-5
  v027 = 1e+5
  v028 = 1e5 + 1
  v069 = 0
  selectCase 0.00001
  case 1e-5
  v069 = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v023` was `10000`, `v024` `0.500000000000000`, `v025` `-3`, `v026` `0.000010000000000`, `v027` `6`, `v028` `100001` and `v069` `1`. Warnings with no name in them and internal errors came up in these scripts. None of them names a line.
- **Run by:** the maintainer

## Calls with an unknown name

- **Claim:** A call with an unknown name warns, and an assignment of `nosuch(1)` or of `calculatePointOnHelx` leaves no value.
- **Script:** excerpt from a longer test script. `outFile` is the path of the results file.

  ```text
  nosuch(1)
  v025 = nosuch(1)
  v026 = nosuch(addToFile(outFile,"T1-01-21|present"))
  v033 = and(true,false)
  v034 = calculatePointOnHelx(1,2,3,4,5)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warnings `Function: nosuch not defined` for each `nosuch` line and `Function: calculatePointOnHelx not defined`. The `and` line warned `Parameter: true,false is not defined.` Reading `v025`, `v026` and `v034` warned that each is not defined. `text` wrote `9999` for them and for `v033`. The line `T1-01-21|present` was in the results file, so the argument of `nosuch` ran. Internal errors came up in these scripts. None of them names a line.
- **Run by:** the maintainer

## A function name with and without parentheses

- **Claim:** A parameter named `sin` and the function `sin` do not get in each other's way here.
- **Script:** excerpt from a longer test script. Each value was then written to a file.

  ```text
  v009 = sin(0)
  v010 = sin (0)
  sin = 5
  v011 = sin
  v012 = sin(0)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v009`, `v010` and `v012` were `0`, and `v011` was `5`.
- **Run by:** the maintainer

## A function name in capitals

- **Claim:** `SIN` is not found.
- **Script:** excerpt from a longer test script. Earlier in it, `sin = 5` ran. Each value was then written to a file.

  ```text
  v024 = SIN(0)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warnings `Function: SIN not defined` and `Parameter: v024 is not defined.`, and `v024` read back as `9999`.
- **Run by:** the maintainer

## `and` and `or` without parentheses

- **Claim:** `true or false and false` gives `false`.
- **Script:** excerpt from a longer test script. The value was then written to a file.

  ```text
  v003 = true or false and false
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v003` was `false`. Internal errors came up in this script, and none of them names a line.
- **Run by:** the maintainer

## Two powers in a row

- **Claim:** `2**3**2` gives `64`.
- **Script:** excerpt from a longer test script. The value was then written to a file.

  ```text
  v002 = 2**3**2
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v002` was `64`. Internal errors came up in this script, and none of them names a line.
- **Run by:** the maintainer

## Reading a parameter that has no value

- **Claim:** Reading a parameter or an element that has no value warns and gives `9999`.
- **Script:** excerpts from a longer test script. `KM` had nothing stored under it, and of `PX` only number 2 was set.

  ```text
  text(KM)
  PX[2]=6
  text(PX[9])
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** The warnings `Parameter: KM is not defined.` and `Parameter: PX[9] is not defined.`, and each value was `9999`.
- **Run by:** the maintainer

