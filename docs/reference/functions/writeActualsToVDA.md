---
name: writeActualsToVDA
group: File Handling
task: Export results and points
description: "Saves filtered actual values to a file in VDA format and returns whether that worked."
calls:
  - writeActualsToVDA([characteristic], [surfacePoints], [alignment], fileName)
arguments:
  - name: characteristic
  - name: surfacePoints
  - name: alignment
  - name: fileName
labels: [Documented]
manual: p. 1-79
old_notes: "`alignment` can only follow `surfacePoints`. `surfacePoints` is `true` for surface points; `false` or no value gives stylus center points. Without `characteristic`, the current one is used; without `alignment`, the base alignment. One of the manual’s short forms (p. 1-79) puts the comma after `characteristic` outside the brackets, unlike its syntax line."
old_citation: "“PCM functions: File commands” (p. 1-79)"
---
