---
name: getActualCurvePointUppTol
group: Measurement Functions
task: Read curve points
description: Gives the upper tolerance of a curve at one point.
calls:
  - getActualCurvePointUppTol(curveName, [loopIndex], pointNumber)
arguments:
  - name: curveName
    type: String
    text: The name of the curve.
  - name: loopIndex
    type: Number
    text: The loop index of the curve. You can leave it out.
  - name: pointNumber
    type: Number
    text: The number of the point on the curve.
returns:
  type: Number
  text: The upper tolerance at that point.
labels: [Documented]
manual: pp. 1-92–1-93
---

## Notes

- With a loop index, it stands before the point number.
- [`getActualCurvePointLowTol`](/docs/reference/functions/getActualCurvePointLowTol.md) gives the lower tolerance.
- **Documented:** The manual's syntax line for this function says `getActualCurvePointLowTol` by mistake. Its examples use `getActualCurvePointUppTol` (p. 1-93).
