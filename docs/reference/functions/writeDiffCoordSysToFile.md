---
name: writeDiffCoordSysToFile
group: File Handling
task: Export results and points
description: "Writes the difference matrix of two coordinate systems to a file."
calls:
  - writeDiffCoordSysToFile([name1], [index1], [actual1], name2, [index2], [actual2], fileName)
arguments:
  - name: name1
  - name: index1
  - name: actual1
  - name: name2
  - name: index2
  - name: actual2
  - name: fileName
labels: [Documented]
manual: p. 1-81
old_notes: "`index1` and `actual1` can only follow `name1`; without `name1`, the base alignment is used. An index is the loop index, by default the current one. `actual1` and `actual2` are `true` (the default) for the actual system and `false` for the nominal one. The manual’s table prints `actual1` as `Actual` (p. 1-82)."
old_citation: "“PCM functions: File commands” (p. 1-81)"
---
