---
name: copyFile
group: File Handling
task: Copy, rename and delete files
description: Copies a file, and replaces a file that already has the new name without asking.
calls:
  - copyFile(fileName, copyName)
arguments:
  - name: fileName
    type: String
    text: The file to copy. A bare file name means a file in the measurement plan's folder.
  - name: copyName
    type: String
    text: The name of the copy. Its name and ending can differ from the old ones. A bare file name means a file in the measurement plan's folder.
labels: [Documented, Known from use]
manual: p. 1-71
warning: This replaces a file that already has the new name, without asking. Check with `fileExists` first.
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
bar = getActualInspectionDir() + "\bar.txt"
// true if bar.txt is already there
display(fileExists(bar))

// The next line replaces bar.txt with a copy of foo.txt.
// Uncomment the line below only if you know what you are doing.
// copyFile(foo, bar)
```

## Notes

- Give the full path for any file outside the measurement plan's folder.
- **Observed in CALYPSO:** With only one name, as in `copyFile("a")`, you get the warning `Two filenames must be given to this function.` and `9999`.
- **Not verified:** Which folder CALYPSO starts from if you give only part of a path, such as `"foo\bar.txt"`. The manual names two.
