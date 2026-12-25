# Control flow

These constructs control which statements run in a ZEISS CALYPSO 2021 PCM script. Put each statement on its own line and use the documented keyword spellings shown below. The CALYPSO 2021 PCM manual describes PCM syntax as case-sensitive (“PCM syntax,” p. 1-60). Some control-flow keywords also accept other casing. **Observed in CALYPSO:** upper-case `FOR … NEXT`, `REPEAT … UNTIL` and `SELECTCASE … ENDSELECT` blocks each closed and ran as written, though the `SELECTCASE` and `ENDSELECT` lines each warned `Incorrect syntax` and named the documented spelling; an `IF … ENDIF` block did not close and stopped the run with the missing-`endif` dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). Use the documented spellings consistently.

The invalid-form diagnostics below are for a script executed with the PCM editor's **Compute** action in a scratch measurement plan; the behavior and exact warning wording are unverified (not verified on an installed 2021 build), except where a claim is marked **Observed in CALYPSO** with its own check stated.

## Branch with `if`

**Documented:** Write `if` and `then` on the opening line, an optional `else` on its own line, and a closing `endif`. If the condition is true, PCM runs the first branch. If it is false, PCM runs the `else` branch if present and otherwise passes to the next statement after `endif`. To test another condition in the alternative branch, nest a separate `if` inside `else`. See the CALYPSO 2021 PCM manual, “PCM functions: Conditions/Loops” (`if_else_endif` and `if_endif`, pp. 1-126–1-127).

```text
pieces = 4
if pieces >= 3 then
    packing = "Crate"
else
    packing = "Sleeve"
endif
```

Here only the first assignment to `packing` runs, setting it to `"Crate"`.

A non-Boolean condition such as `if 3 then` issues a warning and runs neither branch. If an `if` has no matching `endif`, PCM warns and skips from that `if` to the end of the line list that holds it. For a top-level `if`, that is the rest of the script, while statements before it can still run. For an `if` inside a branch, loop body, or case branch, only the rest of that body is skipped, and the statements after the enclosing block still run; the warning appears each time that body runs, and not at all if it never runs. **Observed in CALYPSO:** `if 1 then` ran neither branch and warned that the condition does not supply a boolean value. A top-level `IF … ENDIF`, which no `endif` closes, stopped the run with the missing-`endif` dialog after the lines before it had run. A `for` with no `next` inside an `if` body warned when that body ran, the rest of the body did not run, and the script went on after `endif` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). That an `if` nested in a body has the same reach, and that the warning repeats each time the body runs, is unverified (not verified on an installed 2021 build). See the [missing-`endif` example](../../examples/if-missing-endif.md) for what the editor displays and what `runPCMFile` returns.

## Count with `for`

**Documented:** Write `for` with an index and start value, `to` with an end value, an optional `step` with an increment, and a closing `next` with the same index name. Use whole numbers for the start, end, and step. If you omit `step`, the increment is `1`. See the CALYPSO 2021 PCM manual, “PCM functions: Conditions/Loops” (`for_next`, pp. 1-125–1-126).

```text
total = 0
for bin = 2 to 8 step 3
    total = total + bin
next bin
```

**Documented:** the manual gives `(end - start + 1) / step` as the loop count (`for_next`, pp. 1-125–1-126). The example therefore visits `2`, `5`, and `8`, setting `total` to `15`. PCM evaluates the start, end, and step once before entering the loop. It runs the body at each index that has not passed the end in the direction of the step, and an end value is visited only if a step lands on it. A negative step counts down, so `for bin = 8 to 2 step -3` visits `8`, `5`, and `2`. A start already past the end in the step's direction never runs the body. After the loop, the index holds the last value it was given, not the value past the end.

**Observed in CALYPSO** (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): a body that set the end's parameter from 3 to 1 still ran three passes, so the end was read once. `for bin = 8 to 2 step -3` ran three passes. `for i = 5 to 1 step 2` ran none. After `for i = 1 to 3`, `i` read `3`, not `4`. A fractional step gave a count that depends on rounding: `for i = 0 to 0.3 step 0.1` ran three passes, not the four that exact decimals give, so the manual's whole-number rule matters. The visit set of each pass, and the claim that the manual's count formula does not reliably describe these cases, are unverified (not verified on an installed 2021 build).

A missing `next` warns and skips from the `for` on, with the same reach as a [missing `endif`](#branch-with-if). If the start, end, or step evaluates to a non-number, PCM warns and skips the body. Match the name after `next` to the one after `for`: a mismatched `next otherIndex` makes `otherIndex` the index the loop updates. Keep the index unchanged in the body, since PCM reads it back before adding the step. Use a nonzero step; `step 0` adds nothing to the index and can repeat indefinitely. **Observed in CALYPSO** (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): a body that added `1` to its index in `for i = 1 to 5` ran three passes, at `1`, `3` and `5`, so the index is read back. A header whose start value came out empty warned `Error in 'for' loop: incorrect start value  .` (two blanks, as shown) and skipped the body. The reach of a missing `next` is observed above. The mismatched-`next` binding, a non-number end or step, and the `step 0` behavior are unverified (not verified on an installed 2021 build).

**Observed in CALYPSO:** a reversed range with the default step — the start already past the end — skipped the body entirely: an accumulator the body would have updated kept its starting value, and a following forward `for` loop in the same run still produced its full count, so the skipped loop did not contaminate later statements. When a loop body did run, an assignment made in the body still read its final value after the loop's `next`. Loop headers written with spaces (`for gg = 1 to 3`) and with tight spacing (`for tt=1 to 3`), each closed with a named `next` and the same three-iteration range, each ran to completion, with an accumulator in the body reaching `6` (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). These observations cover the default-step reversed range and the header-spacing shapes shown; the remaining visit-set rules above stay unverified. The [external-parameter advisory](../../lint.md#the-external-parameter-advisory---external-params) restates this observation from the linter's side.

**Observed in CALYPSO:** closing a `for` block with a bare `next` — the keyword alone, with no index name — lost the loop variable: the loop warned with a dialog naming the index, and the loop's index read-back then raised an unhandled-exception error dialog that aborted the whole **Compute**, so the statements after the loop did not run. A line that merely begins with the keyword while no block is open — a top-level assignment to a name such as `nextValue = 0` — drew no warning and the run continued (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). A glued tail is not fatal: a loop closed with `nextstep=0` ran all its passes, and a read of its index after the loop warned once that the parameter was not defined and returned `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

The linter side of that boundary: `pcm-lint` reports a `next` line that would close an open `for` with a bare keyword or a glued, non-index tail as an error before the script runs, so the shape is corrected before the dialog above can repeat (see [Malformed `next` closer](../lint.md#malformed-next-closer-error)). A `next` line with no open `for` is reported as an error too (see [`next` with no open `for`](../lint.md#next-with-no-open-for-error)). **Observed in CALYPSO:** at the top level, a bare `next` warned `Parameter: next is not defined.`, and `next` followed by an index name gave the same warning naming the whole line. Each run went on with the next line (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

In `for tool = 2 to 8` with `next tool`, the linter reads the `to` in `tool` as the separator, so the start value is empty and it treats the loop as skipped. The linter splits every header at the first `to` and the first `step` anywhere in the line, so `for i = 1 to maxSteps` ends the range at `max` with step `s`, and an index such as `stepLimit` puts a `step` before the `to`. **Observed in CALYPSO:** CALYPSO splits the same way (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `for total = 1 to 3` warned `Parameter: tal is not defined.` and that the start value is incorrect, and skipped the loop. `for i = 1 to maxSteps`, with `maxSteps` set to 3, warned that `max` and `s` are not defined and ran the body once. A `step` before the `to` is unverified (not verified on an installed 2021 build). **Observed in CALYPSO:** `for i=1to5step2`, `for i = (1)to(5)step(2)` and `for i = 1 to-1 step-1` each ran three passes, as the spaced headers did (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). In other headers, a `to` or `step` with no space beside it is unverified (not verified on an installed 2021 build). The documented syntax above does not describe this split. The linter warns by default about each header whose split lands inside a name (see [`for`-header split](../lint.md#for-header-split-warning)). Use names that do not contain `to` or `step`, such as `bin` and `limit`, in the header.

## Run at least once with `repeat`

**Documented:** Open with `repeat` and close with `until` followed by the condition. PCM runs the body before testing the condition. If it is true, the loop ends; if false, PCM runs the body again. The body runs at least once, and the loop can repeat indefinitely if the condition stays false. See the CALYPSO 2021 PCM manual, “PCM functions: Conditions/Loops” (`repeat_until`, p. 1-127).

```text
attempts = 0
repeat
    attempts = attempts + 1
until attempts >= 3
```

The body runs three times, leaving `attempts` at `3`.

Without `until`, PCM warns and skips from the `repeat` on, with the same reach as a [missing `endif`](#branch-with-if). **Observed in CALYPSO:** at the top level, a `repeat` with no later `until` stopped the run when it was reached, with the dialog `The repeat loop cannot be calculated without the 'until' expression.`; the lines before it had run, and none after it did (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). If the `until` expression returns a non-Boolean value, PCM warns after evaluating it and ends the loop, with the body already run for that iteration. **Observed in CALYPSO:** an `until` whose name held the number `1` on the first pass warned `Error in repeat loop: PCM condition … does not supply a boolean value.` and ended the loop after that pass, and `until = 3` inside its `repeat` did the same, naming `= 3` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

## Select a case with `selectCase`

**Documented:** After `selectCase`, put a numeric expression, string, or parameter to test. Start each `case` with one or more comma-separated matches: exact values, ranges written with `to` from lower to higher, or comparisons written with `is`, such as `is >= 5`. Cases are tried in order and only the first match runs. If no case matches, PCM runs the optional `caseElse` branch; with no default, no branch runs. Execution continues after `endSelect`. See the CALYPSO 2021 PCM manual, “PCM functions: Conditions/Loops” (`selectCase_endSelect`, pp. 1-128–1-129).

```text
batchSize = 6
selectCase batchSize
    case 1, 2
        tray = "Small"
    case 3 to 6
        tray = "Standard"
    case is >= 5
        tray = "Large"
    caseElse
        tray = "Other"
endSelect
```

Here `6` matches both `3 to 6` and `is >= 5`. PCM sets `tray` to `"Standard"` and skips the later branches.

Include at least one `case` before `caseElse`: with no `case`, only the default can run, and the documented semantics put that branch after all cases (`selectCase_endSelect`, pp. 1-128–1-129). Without `endSelect`, CALYPSO warns and skips from the `selectCase` on, with the same reach as a [missing `endif`](#branch-with-if), and a block with only `caseElse` warns about the missing `case` (not verified on an installed 2021 build).

## Jump with `goto`

The manual does not describe `goto`; every form and outcome in this section is unverified (not verified on an installed 2021 build), except where a claim is marked **Observed in CALYPSO** with its own check stated.

Write `goto` followed by a destination label on the same line. Define the target at the top level of the same script on its own line: use `packDone:` for `goto packDone`, or a bare numbered label such as `200` for `goto 200`. Match the label text exactly, including case, and omit the colon in `goto`.

A numbered label is one token that starts with a digit. A digit-leading line with a blank in it, such as `5 KM=K*10`, is not a label: it is an ordinary statement whose target `5 KM` is not a valid name, so its value is evaluated and nothing is stored, while `5KM=K*10`, with no blank, is a label and runs nothing. **Observed in CALYPSO:** `5 KM=addToFile(…)` wrote its line and warned `Invalid parameter name! 5 KM  ->  0`, and `5KM=addToFile(…)` wrote nothing (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

A named label is one word followed by the line's only colon, its last character, with no `(` before it. The word may hold punctuation, so `i=5:` is the label `i=5`, not an assignment, and `goto i=5` reaches it. **Observed in CALYPSO:** `u2i=5:` ran without a dialog and left no parameter `u2i` defined (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

**Observed in CALYPSO:** the line `5 KM=K*10` inside a `for` body assigned nothing: the loop's own accumulator ended at `7` after its three iterations, and `KM` read back as undefined, with the warning and the `9999` fallback. Had the line assigned, `KM` would have read as a defined value (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The [invalid-assignment-target check](../lint.md#invalid-assignment-target-error) pins the same observation on the linter's side.

```text
state = "Ready"
goto packDone
state = "Waiting"
packDone:
message(state)
```

The forward jump skips the second assignment and resumes after `packDone:`, so the message is `Ready`. A jump to an earlier label starts a new pass through the script and skips statements until that label. A pending jump does not enter a branch or loop to look for a label inside it. A jump out of a `for` body does not end the loop: the remaining passes run with the body skipped, and the jump lands after the loop. Inside a loop body, a jump back to a label earlier in the body lands there only on the next pass. If a destination is missing or misspelled, PCM can keep searching without reaching the end of the script; there is no missing-label warning on that path.

**Observed in CALYPSO** (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): a conditional `goto` back to a top-level label ran the lines from the label three times, while the line before the label ran once. A `goto` inside an `if` body landed on the label after it in the same body, not on a top-level label with the same text after `endif`. A `goto` out of `for i = 1 to 3` to a label after `next` left `i` at `3`. In `for i = 1 to 3`, a jump back to the label at the top of the body, taken once on the first pass, left the body running three times in all, not four. The same jump taken on the last pass of `for i = 1 to 2` left the loop and landed on a top-level label after it. The other statements in this section stay unverified. The linter reports a destination no label spells, a label a jump cannot reach, a jump back misread by a repeated label, a jump back with no way out, a jump out of a `repeat` body, and a jump back inside a loop body that lands only on the next pass; see the [linter guide](../lint.md#goto-with-no-label-error).
