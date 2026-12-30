---
name: addToFile
group: File Handling
task: Read and write text files
description: "Adds the given values to a file as one line, creating the file if needed."
calls:
  - addToFile(fileName, value, ...)
arguments:
  - name: fileName
  - name: value
labels: [Documented, Observed in CALYPSO]
manual: p. 1-71
old_citation: "“PCM functions: File commands” (p. 1-71)"
---

## Behavior

**Documented:** `addToFile(file name,value1,...)` adds a line to a file and creates the file first if it does not exist. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`addToFile`, p. 1-71).

**Observed in CALYPSO:** `addToFile` created a fresh output file in the results directory and appended lines to it. The call returned without a dialog (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

For the folder that a bare file name leads to, see [Create, copy, and delete files from PCM](../where-code-goes.md#create-copy-and-delete-files-from-pcm).
