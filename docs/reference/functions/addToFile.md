---
name: addToFile
group: File Handling
task: Read and write text files
description: Adds a line to a text file, and creates the file if it is not there.
calls:
  - addToFile(fileName, value, ...)
arguments:
  - name: fileName
    type: String
    text: The file to write to. A bare file name means a file in the measurement plan's folder.
  - name: value
    type: Any
    text: What to write on the line. You can give more than one value, with commas between them.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-71
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
addToFile(foo, "bar")
addToFile(foo, "baz")
// foo.txt now ends with the lines bar and baz
```

## Notes

- **Observed in CALYPSO:** In one script, each call added one line, in the order of the calls. The script had called [`deleteFile`](/docs/reference/functions/deleteFile.md) for that file first, so the first `addToFile` created it.
- **Documented:** A bare file name means a file in the folder of the measurement plan. A path without a drive name starts from the [current directory](/docs/reference/functions/getWD.md) (2021 manual, p. 1-71).
- Give the full path. With only a file name, the file still gets written, and then you get to look for it.
- **Documented:** The old lines stay, so the file grows each time the script runs (p. 1-71).
- **Observed in CALYPSO:** Letters such as `ä` and signs such as `°` and `µ` go into the file, but most characters above code 255, such as `Δ`, become a `!` ([record](/docs/evidence/functions/chr.md#codes-from-1-to-4096)). [`addToFileUtf8`](/docs/reference/functions/addToFileUtf8.md) writes those too.
- **Not verified:** What CALYPSO writes between two values on the same line. If it matters, join them into one *String* with `+` and put the separator in yourself.
- **Not verified:** How a *Number* that you give as a value is written. Turn it into a *String* yourself, for example with [`formatL`](/docs/reference/functions/formatL.md), to choose its decimal places.
- **Not verified:** Whether `addToFile` creates a folder that isn't there yet. The manual speaks only of the file.
