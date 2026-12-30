---
name: writeDiffCoordSysToFile
group: File Handling
task: Export results and points
description: Writes the difference matrix of two coordinate systems to a file.
calls:
  - writeDiffCoordSysToFile(name1, [index1], [actual1], name2, [index2], [actual2], fileName)
  - writeDiffCoordSysToFile(name2, [index2], [actual2], fileName)
arguments:
  - name: name1
    type: unknown
    text: The name of the first coordinate system. If you leave it out, the base alignment is used.
  - name: index1
    type: Number
    text: The loop index of the first coordinate system. You can give it only with `name1`. If you leave it out, you get the current one.
  - name: actual1
    type: Boolean
    text: "`true` uses the actual system, `false` the nominal one. You can give it only with `name1`. If you leave it out, it is `true`."
  - name: name2
    type: unknown
    text: The name of the second coordinate system.
  - name: index2
    type: Number
    text: The loop index of the second coordinate system. If you leave it out, you get the current one.
  - name: actual2
    type: Boolean
    text: "`true` uses the actual system, `false` the nominal one. If you leave it out, it is `true`."
  - name: fileName
    type: String
    text: The file to write. A relative path starts at the measurement plan's folder for actual values.
labels: [Documented]
manual: pp. 1-81–1-82
---

## Notes

- **Documented:** The file has one line with twelve numbers, separated by blanks, each with 14 decimal places.
- **Documented:** The first nine numbers are the matrix, row by row, in the order `a11 a12 a13 a21 a22 a23 a31 a32 a33`. The last three are `x`, `y` and `z`.
- **Not verified:** How you write the names of the coordinate systems, for example in quotes. The manual shows only placeholders.
- **Not verified:** What happens if a file with that name already exists.
