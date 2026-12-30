---
name: getActualCurvePointLowTol
group: Measurement Functions
task: Read curve points
description: Gives the lower tolerance of a curve at one point.
calls:
  - getActualCurvePointLowTol(curveName, [loopIndex], pointNumber)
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
  text: The lower tolerance at that point.
labels: [Documented]
manual: p. 1-92
---

## Notes

- With a loop index, it stands before the point number.
- [`getActualCurvePointUppTol`](/docs/reference/functions/getActualCurvePointUppTol.md) gives the upper tolerance.
- **Documented:** The manual's example `getActualCurvePointLowTol("Curve1",3,200)` uses loop index 3 and point 200 (p. 1-92).
