---
name: addToFileUtf8
group: Undocumented functions
task: Read and write text files
description: Adds a line to a text file in UTF-8, which has room for characters that addToFile cannot write.
calls:
  - addToFileUtf8(fileName, value)
arguments:
  - name: fileName
    type: String
    text: The file to write to, with its full path.
  - name: value
    type: String
    text: What to write on the line.
labels: [Observed in CALYPSO]
---

## Example

```pcm
foo = getRESULTS() + "\foo.txt"
bar = getRESULTS() + "\bar.txt"

addToFile(foo, chr(916) + " = 0.02")      // writes ! = 0.02
addToFileUtf8(bar, chr(916) + " = 0.02")  // writes Δ = 0.02
```

## Notes

- **Observed in CALYPSO:** Each call added one line to the file.
- **Observed in CALYPSO:** Every character from [`chr(1)`](/docs/reference/functions/chr.md) to `chr(4096)` went into the file. [`addToFile`](/docs/reference/functions/addToFile.md) wrote a `!` for most of those above 255.
- The program that reads the file must read it as UTF-8. If you see `Â°` in place of `°`, it doesn't.
- Write to a file with only one of the two functions. They store letters such as `ä` differently, so no program can read a mixed file correctly.
- **Not verified:** Whether it takes more than one value, as `addToFile` does. Join the values into one *String* with `+`.
- **Not verified:** Which folder CALYPSO uses for a file name without a path.
- **Not verified:** What you get for a character above 4096, such as `€` or `⌀`.
