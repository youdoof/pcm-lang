---
name: copyFile
group: File Handling
task: Copy, rename and delete files
description: "Copies a file, and overwrites a file that already has the new name."
calls:
  - copyFile(fileName, copyName)
arguments:
  - name: fileName
  - name: copyName
labels: [Documented, Observed in CALYPSO]
manual: p. 1-71
old_citation: "“PCM functions: File commands” (p. 1-71)"
---

## Behavior

**Documented:** `copyFile("file name1","file name2")` saves a copy under the second name, overwriting an existing target. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`copyFile`, p. 1-71).

**Observed in CALYPSO:** `copyFile` copied an output file that `addToFile` had created. The call returned without a dialog (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

For the folder that a bare file name leads to, see [Create, copy, and delete files from PCM](../where-code-goes.md#create-copy-and-delete-files-from-pcm).
