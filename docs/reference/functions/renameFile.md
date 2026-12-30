---
name: renameFile
group: File Handling
task: Copy, rename and delete files
description: Gives a file a new name.
calls:
  - renameFile(oldName, newName)
arguments:
  - name: oldName
    type: String
    text: The file to rename. A bare file name means a file in the measurement plan's folder.
  - name: newName
    type: String
    text: The new name of the file.
labels: [Documented, Known from use]
manual: p. 1-75
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
bar = getActualInspectionDir() + "\bar.txt"

// Rename only if no file has the new name yet.
if not fileExists(bar) then
    renameFile(foo, bar)
endif
```

## Notes

- **Documented:** A bare file name means a file in the folder of the measurement plan. A path without a drive name starts from the [current directory](/docs/reference/functions/getWD.md) (2021 manual, p. 1-75).
- **Observed in CALYPSO:** With only one name, CALYPSO warned `Two filenames must be given to this function.`, and the result stored from the call was `0`. So don't take `0` to mean that it worked.
- **Not verified:** What happens if a file with the new name is already there. Check with [`fileExists`](/docs/reference/functions/fileExists.md) first, as in the example.
- **Not verified:** Whether the new name can be in another folder.
