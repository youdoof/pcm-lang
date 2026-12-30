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

- You can unpack a `.zmp` file with [`unzipFile`](/docs/reference/functions/unzipFile.md) and pack the folder again with `zipDir`, into a file that ends in `.zmp`.
- Give the full path, as in the example.
- **Not verified:** Which folder CALYPSO uses for a name without a path.
- **Not verified:** Whether the files are directly in the zip file or inside a folder in it.
