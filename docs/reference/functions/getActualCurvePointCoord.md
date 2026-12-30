---
name: getActualCurvePointCoord
group: Measurement Functions
task: Read curve points
description: Gives one actual coordinate of one point on a curve.
calls:
  - getActualCurvePointCoord(curveName, coordinate, [loopIndex], pointNumber)
arguments:
  - name: curveName
    type: String
    text: The name of the curve.
  - name: coordinate
    type: String
    text: "Which value you want: `\"X\"`, `\"Y\"`, `\"Z\"`, `\"Angle\"`, `\"Radius\"` or `\"Height\"`."
  - name: loopIndex
    type: Number
    text: The loop index of the curve. You can leave it out.
  - name: pointNumber
    type: Number
    text: The number of the point on the curve.
returns:
  type: Number
  text: The coordinate of that point.
labels: [Documented]
manual: p. 1-91
---

## Notes

- `"X"`, `"Y"` and `"Z"` are Cartesian coordinates. `"Angle"`, `"Radius"` and `"Height"` are polar coordinates.
- With a loop index, it stands before the point number.
- [`getNominalCurvePointCoord`](/docs/reference/functions/getNominalCurvePointCoord.md) gives the nominal value.
- **Documented:** The manual's example `getActualCurvePointCoord("Curve1","Angle",25)` gives the angle of actual point 25 of the feature `Curve1` (p. 1-91).
- **Not verified:** The unit of `"Angle"`, and which alignment the coordinates refer to. The manual names the base alignment of the feature for `getActual`, `getNominal` and `measure` only (p. 1-83).
