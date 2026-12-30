---
name: positionCMM
group: CMM Access
task: Position and movement
description: "Moves the probe straight to a position in machine coordinates, ignoring the clearance planes."
calls:
  - positionCMM(x, y, z, [axis1], [axis2], [axis3])
arguments:
  - name: x
  - name: y
  - name: z
  - name: axis1
  - name: axis2
  - name: axis3
labels: [Documented]
manual: p. 1-115
old_notes: "The manual warns of a collision risk. It brackets `axis1`, `axis2` and `axis3` together, as one optional group: the order in which the axes move, such as `\"Y\",\"Z\",\"X\"` (p. 1-116). The default order is Z, Y, X."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-115)"
---
