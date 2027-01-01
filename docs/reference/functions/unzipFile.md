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

- You can give it a `.zmp` file as it is. You don't have to copy it to a name that ends in `.zip` first. To pack the contents again, use [`zipDir`](/docs/reference/functions/zipDir.md).
- Give the full path, as in the example.
- **Not verified:** Which folder CALYPSO uses for a name without a path.
- **Not verified:** Where the new folder is if you leave out `folder`. Give both values if your script needs the files afterwards.
- **Not verified:** What the new folder is called if you leave out `folder` and the file doesn't end in `.zip`.
