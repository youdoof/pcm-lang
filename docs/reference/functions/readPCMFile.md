---
name: readPCMFile
group: File Handling
task: Run or load PCM files
description: Loads the parameters in a file, and they replace current ones of the same name.
calls:
  - readPCMFile(fileName, ...)
arguments:
  - name: fileName
    type: String
    text: The file to load. You can give the name in pieces, which CALYPSO joins into one.
returns:
  type: Number
  text: "`0` if it worked, `9999` if not."
labels: [Documented, Known from use]
manual: p. 1-74
---

## Example

```pcm
// foo.para, in the plan's folder, holds this line:
//     bar = 25
baz = readPCMFile("foo.para")
display(baz)  // 0 if it worked
```

## Notes

- **Documented:** A value from the file replaces the parameter of the same name, only for this run. The next CNC run uses the original start settings again (2021 manual, p. 1-74).
- **Documented:** A bare file name means a file in the folder of the measurement plan. A path without a drive name starts from the [current directory](/docs/reference/functions/getWD.md) (p. 1-74).
- **Documented:** To let the operator choose the file, ask for its name in a dialog and pass the answer to `readPCMFile`. The manual does this with [`inquireList`](/docs/reference/functions/inquireList.md) (pp. 1-48–1-49).
- **Known from use:** The file can have any ending.
- **Known from use:** To run commands from a file, use [`runPCMFile`](/docs/reference/functions/runPCMFile.md). `readPCMFile` is for parameters.
- **Not verified:** Whether CALYPSO puts a `\` between the pieces of a name. Join the path and name into one *String* with `+` if you are not sure.
- **Not verified:** What happens to a line that is not `name = value`, or to a line inside an `if` whose condition is false.
- **Not verified:** Whether a *String* value that holds a `=`, such as `bar = "a=b"`, comes through unchanged.
- **Not verified:** Whether a failure also stops the run.
