---
name: deleteFile
group: File Handling
task: Copy, rename and delete files
description: Deletes a file, or a whole folder, for good.
calls:
  - deleteFile(path)
arguments:
  - name: path
    type: String
    text: The file to delete. A bare file name means a file in the measurement plan's folder.
labels: [Documented, Known from use]
manual: p. 1-71
warning: This deletes a file for good. You cannot get it back. If you give it the path of a folder, it deletes the whole folder with everything in it. Consider backing up with copyFile beforehand.
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
display(foo)  // the full path of foo.txt in the plan's folder

// The next line deletes the file for good.
// Uncomment the line below only if you know what you are doing.
// deleteFile(foo)
```

## Notes

- **Observed in CALYPSO:** If the file doesn't exist, the script continues, and no warning names the call. No `fileExists` check is needed, but a mistyped name goes unnoticed too.
- **Known from use:** `deleteFile` also deletes a folder.
- Give the full path for any file outside the measurement plan's folder.
- **Not verified:** Which folder CALYPSO starts from if you give only part of a path, such as `"foo\bar.txt"`. The manual names two.
- **Not verified:** What `deleteFile` deletes if you give it a folder and a file name with a comma between them. Join them into one *String* with `+`, as in the example.
