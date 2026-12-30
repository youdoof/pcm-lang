# Omit the closing `endif`

<!-- docscheck-expect if-missing-endif.para: 2: error [unclosed-block] -->

- **Input:** [`if-missing-endif.para`](if-missing-endif.para)
- **Purpose:** Show what happens to a script when an `if` block has no `endif`.
- **Version:** ZEISS CALYPSO 2021.
- **Setup:** Open a scratch measurement plan with PCM available. No features, characteristics, existing parameters, or measurement run are needed.

**Not verified:** This snippet itself has not been run. The outcome under **Compute** below comes from a recorded run of a similar block. [Control flow](../docs/reference/control-flow.md#a-block-with-no-last-line) says what is known about the other unclosed blocks. If the machine has a traffic light, it may have to be green for the script to run.

## Compute the whole script in the PCM editor

**Entry point:** Paste the snippet as written, select all three lines, and choose **Compute**.

**Observed in CALYPSO:** An `if` block written in capitals, `IF … ENDIF`, stopped the script, because `ENDIF` does not count as `endif`. The block was outside any other block, as it is here ([record](../docs/evidence/control-flow.md#if--endif-in-capitals-and-a-missing-endif)).

- **Behavior:** The line before the block had run, and the line after it did not. Here that means that `slotsPacked` becomes `5`.
- **Diagnostics:** A warning said `The if condition cannot be calculated without the 'endif' expression.`

**Not verified:** The line inside the block is skipped too, so `Pack complete` is never displayed. It is also unknown whether **Compute** displays a number for this script.

## Execute the text through `runPCMFile`

**Entry point:** Save the snippet as plain text with Windows line endings, named `if-missing-endif.para` in the current measurement plan directory. In the PCM editor, select just the expression `runPCMFile("if-missing-endif.para")` and choose **Compute**. This executes the file as a script.

**Documented:** `runPCMFile` gives `0` if the file exists and `9999` after an error (2021 manual, pp. 1-75–1-76). The manual does not say whether an unclosed block in the file counts as an error.

**Not verified:**

- The block is skipped and the same warning appears, as when you compute the script itself.
- The call still gives `0`.
