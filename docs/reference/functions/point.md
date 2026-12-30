---
name: point
group: Mathematical Functions
task: Points and vectors
description: "Point at given coordinates, with an optional normal vector."
calls:
  - point(x, y, z, [normalX], [normalY], [normalZ])
arguments:
  - name: x
  - name: y
  - name: z
  - name: normalX
  - name: normalY
  - name: normalZ
labels: [Documented]
manual: p. 1-65
old_notes: "The manual brackets the three normal components together, as one optional group. Two calls in a parameter table (p. 1-5), such as `point(-20.30,40,0,0,1)`, have only five arguments. This page reads the period as a misprinted comma, because `point(-60,30,40,0,0,1)` in the same table has six. The normal vector must have the length 1 (p. 1-11)."
old_citation: "“Generating functions” (p. 1-65)"
---
