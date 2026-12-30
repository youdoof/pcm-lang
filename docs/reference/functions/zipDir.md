---
name: zipDir
group: Undocumented functions
task: Zip files
description: Packs a folder into a zip file.
calls:
  - zipDir(folder, [file])
arguments:
  - name: folder
    type: String
    text: The path of the folder to pack.
  - name: file
    type: String
    text: The zip file to make, with any ending. Left out, you get a `.zip` file with the name of the folder.
labels: [Known from use]
---

## Example

```pcm
// foo is a folder in the measurement plan's folder.
foo = getActualInspectionDir() + "\foo"
bar = getActualInspectionDir() + "\bar.zip"

zipDir(foo)       // makes foo.zip
zipDir(foo, bar)  // makes bar.zip

display(fileExists(foo + ".zip"))  // true if foo.zip is beside foo
```

## Notes

- `file` can end in `.zmp`. That way you can pack a `.zmp` file again after you unpack it with [`unzipFile`](/docs/reference/functions/unzipFile.md).
- Give the full path, as in the example.
- **Not verified:** Which folder CALYPSO uses for a name without a path.
- **Not verified:** Where the zip file is if you leave out `file`. The last line of the example checks whether it is beside the folder.
- **Not verified:** Whether the files are directly in the zip file or inside a folder in it.
