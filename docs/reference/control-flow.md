# Control flow

A script runs its lines from top to bottom. Control flow statements change that: they skip lines, choose between them or run them again.

| You want to | Use |
| --- | --- |
| Run lines only when something is true | [`if`](#if) |
| Repeat lines a counted number of times | [`for`](#for) |
| Repeat lines until something is true | [`repeat`](#repeat) |
| Pick one of several branches by one value | [`selectCase`](#selectcase) |
| Jump to another line | [`goto`](#goto) |

The lines between the first and last line of an `if`, `for`, `repeat` or `selectCase` are its **block**. Put each statement on its own line, and write the words with the capitals shown here. [Core syntax](/docs/reference/core-syntax.md) explains the names `foo`, `bar` and `baz` in the examples.

## `if`

`if` runs lines only when a condition is true.

<!-- docscheck-expect: 7: advisory [external-parameter-read] -->
```pcm
foo = 4
if foo >= 3 then
    bar = "big"
else
    bar = "small"
endif
display(bar)  // big
```

**Documented:** (2021 manual, pp. 1-126–1-127)

- Write `if`, the condition and `then` on the first line, and close with `endif`.
- `else` is optional and goes on its own line. Its lines run when the condition is false.
- To test a second condition, put another `if` inside `else`. The manual has no `elseif`.

**Observed in CALYPSO:** Two mistakes in the `if` line ([record](/docs/evidence/control-flow.md)).

- With `if 1 then`, and with one `=` as in `if foo = 1 then`, neither branch ran, although `foo` was 1. CALYPSO warned that the condition `does not supply a boolean value`. Use a condition that gives a *Boolean*, which is `true` or `false`, and compare with `==`.
- With `if(1 == 2) then`, the line inside ran although the condition is false. CALYPSO warned `Function: if not defined`. Put a space after `if`.

**Linter-only:** `pcm-lint` reports a [condition that is not one expression](/docs/lint.md#malformed-condition-error), an [`elseif` line](/docs/lint.md#elseif-line-error) and [wrong capitals](/docs/lint.md#miscased-if-word-warning) in these words.

## `for`

`for` runs the same lines several times and counts for you.

```pcm
for foo = 2 to 8 step 3
    display(foo)  // 2, then 5, then 8
next foo
```

**Documented:** (2021 manual, pp. 1-125–1-126)

- Write `for`, the counter, `=`, the first number, `to` and the last number.
- The counter goes up by 1. To change that, add `step` and a number.
- Close with `next` and the same counter name.
- Use whole numbers.

Follow these three rules:

- Do not use a name that contains `to` or `step` in the `for` line. `total`, `tool`, `stop` and `maxSteps` all do.
- Do not change the counter inside the loop.
- Write the counter's name after `next`, every time.

**Observed in CALYPSO:** How often a loop runs ([record](/docs/evidence/control-flow.md), and [the one for `-1`](/docs/evidence/fmt.md#spaces-around--in-a-for-header)).

| You write | What happens |
| --- | --- |
| `for foo = 1 to 3` | Runs 3 times. Afterwards `foo` is 3, not 4. |
| `for foo = 8 to 2 step -3` | Counts down. Runs 3 times. |
| `for foo = 5 to 1` | Does not run, because the start is already past the end. The script goes on after `next`. |
| `for foo = 5 to 1 step 2` | Does not run either. |
| `for foo = -1 to 1` | Does not run. Without the spaces around `=`, as in `for foo=-1 to 1`, it runs 3 times. |
| `for foo = 0 to 0.3 step 0.1` | Runs 3 times, not 4. This is why you use whole numbers. |
| `foo = foo + 1` inside `for foo = 1 to 5` | Runs 3 times, not 5. |

- The end value is read once. Changing it inside the loop does not change how often the loop runs.
- A value you set inside the loop is still there after `next`.

**Observed in CALYPSO:** What you see when the `for` or `next` line is wrong ([record](/docs/evidence/control-flow.md)).

| What you see | Cause and fix |
| --- | --- |
| `Parameter: tal is not defined.` The loop is skipped. | The counter is called `total`, which contains `to`. Rename it. |
| Warnings that `max` and `s` are not defined. The loop runs once. | The last value is called `maxSteps`, which contains `step`. Rename it. |
| `Parameter: foo is not defined.`, naming your counter, then an `Unhandled exception` error. **Compute** stops. The error can come back several times before you get out of it. | `next` stands alone. Write the counter after it: `next foo`. |
| The loop runs, but reading the counter afterwards warns that it is not defined and gives `9999`. | The loop was closed by `next` stuck to other text, as in `nextstep=0`. Close it with `next foo`, and do not start a name inside the loop with `next`. |
| `Parameter: next is not defined.`, or the same warning with the whole line. The script goes on. | This `next` has no `for` above it. |

**Linter-only:** `pcm-lint` finds several of these before you run the script: a [missing](/docs/lint.md#missing-block-terminator-error) or [wrong](/docs/lint.md#fornext-index-mismatch-error) `next`, a [`next` without a name](/docs/lint.md#malformed-next-closer-error), [`to` or `step` inside a name](/docs/lint.md#for-header-split-warning), [`step 0`](/docs/lint.md#step-0-warning), a [range that runs backwards](/docs/lint.md#reversed-for-range-warning) and a [changed counter](/docs/lint.md#loop-index-reassigned-warning).

Less common cases:

- **Documented:** The manual gives the number of passes as `(end - start + 1) / step`. Do not rely on that with a step other than 1. For `8 to 2 step -3` it gives 1.67, and the loop in the table above ran 3 times.
- **Observed in CALYPSO:** `for foo=1to5step2` runs like the spaced line. This was seen with whole numbers, round brackets and a minus sign ([record](/docs/evidence/control-flow.md#headers-without-spaces)). Keep the spaces anyway, except around `=` before a minus sign, as the table above shows.
- **Not verified:** The warning `Error in 'for' loop:` with `incorrect start value` comes from a counter such as `total` too. It appeared in the same script and names no loop, but no other loop there failed to run.
- **Not verified:** The first value and the step are read only once, like the end value.
- **Not verified:** The last value is reached only if a step lands on it.
- **Not verified:** If the name after `next` differs from the one after `for`, the loop counts with the name after `next`.
- **Not verified:** A last value or step that is not a number gives a warning and skips the loop.
- **Not verified:** `step 0` can repeat without ending. Do not use it.
- **Not verified:** A name with `step` in it before the `to` breaks the line too.
- **Not verified:** Whether `for foo to 5`, without `=`, counts from the value `foo` already has. The manual writes the line with `=`, and `pcm-lint` [reports it without](/docs/lint.md#malformed-for-header-error).

## `repeat`

`repeat` runs lines again and again until a condition is true. Use it when you don't know the number of passes in advance.

```pcm
foo = 0
repeat
    foo = foo + 1
until foo >= 3
display(foo)  // 3
```

**Documented:** (2021 manual, p. 1-127)

- The condition goes after `until`.
- The condition is tested after the lines have run, so they always run at least once.
- If the condition never becomes true, the loop does not end.
- The manual prints the whole loop on one line, `repeat DEFINITION until CONDITION`. Put `until` on its own line anyway: a `repeat` with `until` on the same line [stopped a script](#a-block-with-no-last-line).

**Known from use:** **Ctrl+Y** stops a running script. Use it to get out of a loop that does not end.

**Observed in CALYPSO:** With `until foo`, where `foo` was 1, and with `until = 3`, the loop ended after that pass. The warning was `Error in repeat loop: PCM condition … does not supply a boolean value.` Use a condition that gives a *Boolean* ([record](/docs/evidence/control-flow.md#an-until-condition-that-is-not-a-boolean)).

## `selectCase`

`selectCase` compares one value with several cases and runs the lines of the first one that fits.

```pcm
foo = 6
selectCase foo
    case 1, 2
        bar = "low"
    case 3 to 6
        bar = "middle"
    case is >= 5
        bar = "high"
    caseElse
        bar = "other"
endSelect
display(bar)  // middle
```

The value 6 fits both `3 to 6` and `is >= 5`. Only the first one runs.

**Documented:** (2021 manual, pp. 1-128–1-129)

- After `selectCase`, write what to test: a numeric expression, a *String* or a parameter.
- After `case`, write one or more matches, with commas between them.

| Match | Example |
| --- | --- |
| An exact value | `case 1, 2` |
| A range, lower value first | `case 3 to 6` |
| A comparison, written with `is` | `case is >= 5` |

- `caseElse` is optional. Its lines run when no case fits. Without it, nothing runs.
- The script goes on after `endSelect`.

**Known from use:** Do not mix numbers and *Strings* in the cases of one `selectCase`.

**Linter-only:** `pcm-lint` reports `case is <=-1`, with [a minus sign right after the operator](/docs/lint.md#sign-after-an-operator-error). Write `case is <= (-1)`. It also reports a [comparison without `is`](/docs/lint.md#case-comparison-without-is-error), a [range written backwards](/docs/lint.md#reversed-case-range-error), a [case value used twice](/docs/lint.md#duplicate-case-value-warning) and a [case after `caseElse`](/docs/lint.md#case-structure-error).

Less common cases:

- **Not verified:** Whether CALYPSO accepts `case is <=-1`.
- **Not verified:** Whether `is` works without a comparison, as in `case is not true`.
- **Not verified:** With no `case` before it, `caseElse` draws a warning about the missing `case`.

## A block with no last line

A block needs its `endif`, `next`, `until` or `endSelect`. Without it, part of your script may not run.

**Observed in CALYPSO:** What three unclosed blocks did ([record](/docs/evidence/control-flow.md)).

- An `if` block written in capitals, `IF … ENDIF`, stopped the script, because `ENDIF` does not count as `endif`. The warning was `The if condition cannot be calculated without the 'endif' expression.` The lines before it had run. The block was outside any other block.
- A `repeat` with `until` on the same line, and none on a later line, stopped the script there with `The repeat loop cannot be calculated without the 'until' expression.`
- A `for` with no `next` inside an `if` gave `The for loop cannot be calculated without the 'next' expression.` The rest of that `if` block was skipped, and the script went on after `endif`.

**Not verified:**

- The same happens to any unclosed block: CALYPSO skips to the end of the block around it, or to the end of the script.
- `selectCase` without `endSelect` behaves this way too.
- Inside a loop, the warning appears on every pass.

**Linter-only:** `pcm-lint` reports [an unclosed block](/docs/lint.md#missing-block-terminator-error).

## Capital letters

**Documented:** PCM is case-sensitive (2021 manual, p. 1-60).

**Observed in CALYPSO:** Some words are accepted in capitals and some are not ([record](/docs/evidence/control-flow.md)). Do not rely on it.

| In capitals | What happened |
| --- | --- |
| `FOR … NEXT`, `REPEAT … UNTIL` | Ran as written. |
| `SELECTCASE … ENDSELECT` | Ran, with an `Incorrect syntax` warning on both lines. |
| `IF … ENDIF` | The block did not close, and the script stopped with the missing-`endif` dialog. |

## `goto`

`goto` jumps to a **label**, a line that only marks a place.

```pcm
foo = "Ready"
goto bar
foo = "Waiting"
bar:
display(foo)  // Ready
```

Use `if`, `for`, `repeat` or `selectCase` when one of them can do the job. A script full of jumps is hard to follow, and the manual does not describe `goto`, so much of its behavior is unchecked.

**Observed in CALYPSO:** What jumps did ([record](/docs/evidence/control-flow.md)).

- A label alone on its line with a colon, as in `bar:`, was found by `goto bar`, without the colon.
- A `goto` inside an `if` block skipped the lines before the label that came after it in the same block, and landed there. The same label after `endif` was not used.
- A jump back to an earlier label repeated the lines from the label. The lines before the label did not run again.
- A `goto` on the first pass of `for foo = 1 to 3`, to a label after `next`, left `foo` at 3.
- A jump back to a label at the top of a `for` block did not repeat the pass. Taken once, on the first of 3 passes, it left 3 passes in all, not 4.
- The same jump on the last pass left the loop and landed on a label with the same name after it.

**Linter-only:** `pcm-lint` reports a [missing label](/docs/lint.md#goto-with-no-label-error), a [label inside a block](/docs/lint.md#goto-to-a-label-in-a-block-warning), a [repeated label](/docs/lint.md#goto-misread-by-a-repeated-label-warning), a [jump back with no way out](/docs/lint.md#backward-goto-with-no-way-out-warning) and jumps [out of `repeat`](/docs/lint.md#goto-out-of-a-repeat-body-warning) or [back inside a loop](/docs/lint.md#goto-back-inside-a-loop-body-warning).

**Observed in CALYPSO:** Three lines that do not do what they seem to ([record](/docs/evidence/control-flow.md)).

| You write | What happened |
| --- | --- |
| `5KM=…`, with a call that writes to a file | Nothing was written, and no warning named the line. |
| `5 KM=K*10` | The value was calculated but not stored, with a warning about the name `5 KM`. |
| `u2i=5:` | No warning, and `u2i` got no value. |

**Not verified:**

- A jump forward outside any block skips the lines before the label, as in the example.
- A label can also be a number without a colon, such as `200`, used as `goto 200`.
- The label must be spelled the same in both places, capitals included.
- A missing or misspelled label can keep CALYPSO searching without end, with no warning.
- A jump back that is not inside an `if` repeats without end, unless another `goto` leads out of those lines.
- A `goto` out of a `repeat` block may never end. The lines are skipped on every pass, so nothing in them can make the `until` condition true.
- A jump back inside a loop may never end if it is taken on the last pass and no label outside the loop has that name.
- A jump does not go into a block to look for its label. Put the label outside all blocks.
- A `goto` out of a `for` block does not end the loop: the other passes run with their lines skipped, and then the jump lands.
- `5KM=…` is read as a label, because it starts with a digit and has no blank. `u2i=5:` is read as a label called `u2i=5`.
- A named label is one word, with its only colon at the end and no `(` before it.
