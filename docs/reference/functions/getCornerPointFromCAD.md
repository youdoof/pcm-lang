---
name: getCornerPointFromCAD
group: Measurement Functions
task: Alignments and CAD corners
description: Gives you the vector to the minimum or maximum corner of the CAD model, in the base alignment.
calls:
  - getCornerPointFromCAD(extremum)
arguments:
  - name: extremum
    type: String
    text: "`\"min\"` for the XYZ minimum, or `\"max\"` for the XYZ maximum."
returns:
  type: Vector
  text: The minimum or maximum corner of the CAD model, in the base alignment.
labels: [Documented]
manual: pp. 1-93–1-94
---

## Notes

- **Documented:** The result is a vector, so a parameter that holds it has the attributes `x`, `y` and `z` (p. 1-12). See [points and vectors](/docs/reference/attributes.md#points-and-vectors).
