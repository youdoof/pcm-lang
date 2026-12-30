---
name: deleteFile
group: File Handling
task: Copy, rename and delete files
description: "Deletes a file."
calls:
  - deleteFile(fileName)
arguments:
  - name: fileName
labels: [Documented, Observed in CALYPSO]
manual: p. 1-71
old_citation: "“PCM functions: File commands” (p. 1-71)"
---

## Behavior

**Documented:** `deleteFile(file name)` deletes the specified file. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`deleteFile`, p. 1-71).

**Observed in CALYPSO:** in a run that created an output file with `addToFile` and copied it with `copyFile`, `deleteFile` on a file that had never been created drew no warning and the run continued, and the closing `deleteFile` calls on both files returned normally too (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

For the folder that a bare file name leads to, see [Create, copy, and delete files from PCM](../where-code-goes.md#create-copy-and-delete-files-from-pcm).
