---
name: unzipFile
group: Undocumented functions
task: Zip files
description: Unpacks a zip file into a folder.
calls:
  - unzipFile(file, [folder])
arguments:
  - name: file
    type: String
    text: The path of the file to unpack.
  - name: folder
    type: String
    text: The folder to unpack into. Left out, a `.zip` file is unpacked into a folder with the same name.
labels: [Known from use]
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.zip"
bar = getActualInspectionDir() + "\bar"

unzipFile(foo)       // unpacks into a folder named foo
unzipFile(foo, bar)  // unpacks into the folder bar
```

## Notes

- You can also unpack a `.zmp` file. To pack the folder again, use [`zipDir`](/docs/reference/functions/zipDir.md).
- Give the full path, as in the example.
- **Not verified:** Which folder CALYPSO uses for a name without a path.
- **Not verified:** What the new folder is called if you leave out `folder` and the file does not end in `.zip`.
