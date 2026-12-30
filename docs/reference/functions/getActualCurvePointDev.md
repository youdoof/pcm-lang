---
name: getActualCurvePointDev
group: Measurement Functions
task: Read curve points
description: Gives the deviation of a curve at one point.
calls:
  - getActualCurvePointDev(curveName, [loopIndex], pointNumber)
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
  text: The deviation at that point.
labels: [Documented]
manual: pp. 1-91–1-92
---

## Notes

- With a loop index, it stands before the point number.
- [`getActualCurvePointDevX`](/docs/reference/functions/getActualCurvePointDevX.md), [`getActualCurvePointDevY`](/docs/reference/functions/getActualCurvePointDevY.md) and [`getActualCurvePointDevZ`](/docs/reference/functions/getActualCurvePointDevZ.md) give the deviation along one axis.
- **Documented:** The manual's example `getActualCurvePointDev("Curve1",3,200)` uses loop index 3 and point 200 (p. 1-92).
