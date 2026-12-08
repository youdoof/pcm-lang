# Core syntax: Display a sample count

- **Input:** [`core-syntax.para`](core-syntax.para)
- **Purpose:** Show a full-line comment, an inline comment, indentation, a blank line, and an assignment using a name with an underscore. Display a quoted label and the calculated count.
- **Version:** ZEISS CALYPSO 2021.
- **Entry point:** In the PCM editor, paste the snippet, select the whole snippet, and choose **Compute** to execute it as a script. Use the file as a source of text for the editor.
- **Setup:** Open a scratch measurement plan with PCM available. No features, characteristics, existing parameters, or measurement run are needed. No machine connection is required. If a machine traffic light is present, it must be green for the script to run.

## Expected outcome

- **Behavior:** CALYPSO ignores the comments and blank line, assigns `9` to `sample_count`, and opens a message containing `Sample count: 9` (not verified on an installed 2021 build).
- **Diagnostics:** No warning is expected. The message is requested by the script (not verified on an installed 2021 build).
- **Return value and display:** The script discards the `0` returned by `message`. **Compute** displays no separate numeric result for the whole script selection; the `9` is part of the message text (not verified on an installed 2021 build).

**Manual evidence:** CALYPSO 2021 PCM manual, “PCM syntax” and “Variables in PCM” (p. 1-60), “Arithmetic and comparative operators in PCM” (p. 1-61), and “PCM functions: Input and output” (`message`, p. 1-70).

**Runtime check:** This example has not been run on an installed 2021 build.
