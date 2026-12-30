---
name: getActualCurvePointDevY
group: Measurement Functions
task: Read curve points
description: Gives the deviation of one curve point in the Y direction.
calls:
  - getActualCurvePointDevY(curveName, [loopIndex], pointNumber)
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
  text: The deviation in the Y direction.
labels: [Documented]
manual: p. 1-92
---

## Notes

- With a loop index, it stands before the point number.
- [`getActualCurvePointDevX`](/docs/reference/functions/getActualCurvePointDevX.md) and [`getActualCurvePointDevZ`](/docs/reference/functions/getActualCurvePointDevZ.md) give the other directions.
