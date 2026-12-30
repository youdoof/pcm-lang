---
name: writeBliskFinishFile
group: File Handling
task: CT and blade data
description: Writes the finish file for BLADE PRO, `bliskfinish.xml`.
calls:
  - writeBliskFinishFile(bliskName)
arguments:
  - name: bliskName
    type: String
    text: Any name for the blisk. Use the same one in `writeBliskStartFile`.
labels: [Documented]
manual: p. 1-80
---

## Notes

- **Documented:** If you defined a Turbine Blade element in a loop, call it in the [post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings).
- [`writeBliskStartFile`](/docs/reference/functions/writeBliskStartFile.md) writes the matching start file.
- **Not verified:** Which folder the file goes to.
