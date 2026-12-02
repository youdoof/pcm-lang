# Omit the closing `endif`

- **Input:** [`if-missing-endif.para`](if-missing-endif.para)
- **Purpose:** Show that a missing `endif` skips the incomplete block even when its condition would be true, and that a warning and a numeric result are separate outcomes.
- **Version:** ZEISS CALYPSO 2021.
- **Setup:** Open a scratch measurement plan with PCM available. No features, characteristics, existing parameters, or measurement run are needed. If a machine traffic light is present, it must be green for the script statements to run.

## Compute the whole script in the PCM editor

**Entry point:** Paste the snippet as written, select all three lines, and choose **Compute**.

- **Behavior:** The assignment sets `slotsPacked` to `5`. CALYPSO skips the incomplete `if` block; `Pack complete` is never displayed.
- **Diagnostics:** **Compute** issues a missing-`endif` warning. The displayed wording is unverified.
- **Return value and display:** **Compute** displays no numeric result for the script selection.

## Execute the text through `runPCMFile`

**Entry point:** Save the snippet as plain text with Windows line endings, named `if-missing-endif.para` in the current measurement plan directory. In the PCM editor, select just the expression `runPCMFile("if-missing-endif.para")` and choose **Compute**. This executes the file as a script.

- **Behavior:** The file assigns `5` to `slotsPacked` and skips the incomplete block, so `Pack complete` is never displayed.
- **Diagnostics:** The missing-`endif` warning still appears when the file is called from **Compute**. The displayed wording is unverified.
- **Return value and display:** The call returns `0` on completion, which **Compute** displays for the single expression. The missing terminator does not trigger a `9999` return.

**Manual evidence:** CALYPSO 2021 PCM manual, “Testing a PCM expression” (p. 1-25), “PCM functions: File commands” (`runPCMFile`, pp. 1-75–1-76), and “PCM functions: Conditions/Loops” (`if_endif`, p. 1-127). The manual describes `0` for a successful file call and `9999` for an error; the missing-block warning in this example still allows the file call to complete with `0`.

**Runtime check:** Neither entry point has been checked on an installed 2021 build.
