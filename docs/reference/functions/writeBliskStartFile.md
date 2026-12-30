---
name: writeBliskStartFile
group: File Handling
task: CT and blade data
description: Writes the start file for BLADE PRO, `bliskstartup.xml`.
calls:
  - writeBliskStartFile(bliskName)
arguments:
  - name: bliskName
    type: String
    text: Any name for the blisk. Use the same one in `writeBliskFinishFile`.
labels: [Documented]
manual: p. 1-80
---

## Notes

- **Documented:** If you defined a Turbine Blade element in a loop, call it in the [pre settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings).
- [`writeBliskFinishFile`](/docs/reference/functions/writeBliskFinishFile.md) writes the matching finish file.
- **Not verified:** Which folder the file goes to.
