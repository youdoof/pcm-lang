---
name: writeActualsToFile
group: File Handling
task: Export results and points
description: "Saves filtered actual values to a file and returns whether that worked."
calls:
  - writeActualsToFile([characteristic], [surfacePoints], [alignment], fileName)
arguments:
  - name: characteristic
  - name: surfacePoints
  - name: alignment
  - name: fileName
labels: [Documented]
manual: p. 1-78
old_notes: "`alignment` can only follow `surfacePoints`. `surfacePoints` is `true` for surface points; `false` or no value gives stylus center points. Without `characteristic`, the current one is used; without `alignment`, the base alignment. A Curve Form characteristic takes only `characteristic` and `fileName`, and always gives surface points (p. 1-79)."
old_citation: "“PCM functions: File commands” (p. 1-78)"
---
