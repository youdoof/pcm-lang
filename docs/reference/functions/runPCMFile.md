---
name: runPCMFile
group: File Handling
task: Run or load PCM files
description: Runs the PCM commands in a text file, where you call it.
calls:
  - runPCMFile(fileName)
arguments:
  - name: fileName
    type: String
    text: The file to run. A bare file name means a file in the measurement plan's folder.
returns:
  type: Number
  text: "`0` after a successful call, `9999` after an error."
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-75–1-76
---

## Example

```pcm
// foo.txt, in the plan's folder, holds this line:
//     display("Hi from the file")
bar = runPCMFile("foo.txt")
display(bar)  // 0 if it worked
```

## Notes

- **Documented:** The file holds normal PCM code, and you need the option PCM Technology. A bare file name means a file in the folder of the measurement plan, and a path without a drive name starts from the [current directory](/docs/reference/functions/getWD.md) (2021 manual, p. 1-76).
- **Documented:** The manual says that if the file is missing, the CNC run stops. Its examples say the result is `9999` when the file is not there (p. 1-76). Check with [`fileExists`](/docs/reference/functions/fileExists.md) first.
- **Observed in CALYPSO:** Parameters that a file set were there after the call.
- **Observed in CALYPSO:** A `0` doesn't prove that every line worked. In a file with only a line feed between two lines, the second parameter was not set, yet the result was `0` and no message came up. Save the file with [CR LF line ends](/docs/lint.md#bare-line-feed-error).
- **Known from use:** The file can have any ending.
- **Known from use:** You can change the code in the file without opening the measurement plan.
- To run a file without a call, give it one of [the names that CALYPSO runs by itself](/docs/reference/where-code-goes.md#files-that-run-by-themselves).
- **Not verified:** Whether the file can read parameters that the script set before the call.
- **Not verified:** Whether an error in one line of the file counts as an error of the call, and whether it stops the run.
- **Not verified:** Whether `runPCMFile` joins several values into one file name, as `readPCMFile` does. Give it one *String*.
