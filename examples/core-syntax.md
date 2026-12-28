# Core syntax: Display a sample count

- **Input:** [`core-syntax.para`](core-syntax.para)
- **Purpose:** Show a full-line comment, an inline comment, a blank line, an assignment using a name with an underscore, and an indented `if` block. Display a quoted label and the calculated count when the count is greater than 5.
- **Version:** ZEISS CALYPSO 2021.
- **Entry point:** In the PCM editor, paste the snippet, select the whole snippet, and choose **Compute** to execute it as a script. Use the file as a source of text for the editor.
- **Setup:** Open a scratch measurement plan with PCM available. No features, characteristics, existing parameters, or measurement run are needed. No machine connection is required. If a machine traffic light is present, it must be green for the script to run (not verified on an installed 2021 build).

## Expected outcome

- **Behavior:** CALYPSO ignores the comments and blank line, assigns `9` to `sample_count`, finds that `9` is greater than `5`, and opens a message containing `Sample count: 9` (not verified on an installed 2021 build).
- **Diagnostics:** No warning is expected. The message is requested by the script (not verified on an installed 2021 build).
- **Return value and display:** The script discards the `0` returned by `message`. **Compute** displays no separate numeric result for the whole script selection; the `9` is part of the message text (not verified on an installed 2021 build).

**Manual evidence:** CALYPSO 2021 PCM manual, “PCM syntax” and “Variables in PCM” (p. 1-60), “Arithmetic and comparative operators in PCM” (p. 1-61), “PCM functions: Input and output” (`message`, p. 1-70), and “PCM functions: Conditions/Loops” (`if_endif`, p. 1-127).

**Runtime check:** This example has not been run on an installed 2021 build.
