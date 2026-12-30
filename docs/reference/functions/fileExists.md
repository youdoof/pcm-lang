---
name: fileExists
group: File Handling
task: Find folders and files
description: Tells you whether a file is there.
calls:
  - fileExists(fileName)
arguments:
  - name: fileName
    type: String
    text: The path and name of the file. A path can start from the folder of the measurement plan.
returns:
  type: Boolean
  text: "`true` if the file is there, `false` if not."
labels: [Documented, Known from use]
manual: p. 1-73
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
if not fileExists(foo) then
    addToFile(foo, "bar")  // only if foo.txt is not there yet
endif
```

## Notes

- **Documented:** You can give a full path, such as `"c:\temp\points.txt"`, or one that starts from the folder of the measurement plan, such as `"geoactuals\Circle1"` (2021 manual, p. 1-73).
- Check with `fileExists` before you use a function that could replace a file you want to keep.
- **Not verified:** Whether `fileExists` finds a folder. The manual speaks only of files.
- **Not verified:** What happens if you give a folder and a file name with a comma between them. Join them into one *String* with `+`, as in the example.
