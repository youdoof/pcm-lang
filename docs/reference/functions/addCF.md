---
name: addCF
group: Measurement Functions
task: Choose what runs, or stop
description: Adds characteristics, or whole groups, to the scope of measurement.
calls:
  - addCF(characteristicName, ...)
  - addCF(list)
arguments:
  - name: characteristicName
    type: String
    text: The name of a characteristic or of a group of characteristics. Add as many as you need, with commas between them.
  - name: list
    type: List
    text: A List of those names.
labels: [Documented]
manual: p. 1-83
---

## Notes

- The characteristics you add are always checked, even if they are not selected at CNC start.
- To replace the selection instead of adding to it, use [`setCF`](/docs/reference/functions/setCF.md).
- **Documented:** The manual builds the List from a file with [`readListFile`](/docs/reference/functions/readListFile.md) and then passes it to `addCF` (p. 1-74).
- **Documented:** An example in the manual calls `addCF` from a script that goes in the [pre settings of the measurement plan](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) or in the file `inspection_start_pcm.txt` (p. 1-55).
- **Not verified:** Whether `addCF` also works in scripts that stand somewhere else.
