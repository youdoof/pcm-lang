---
name: getNominalCurvePointCoord
group: Measurement Functions
task: Read curve points
description: Gives one nominal coordinate of one point on a curve.
calls:
  - getNominalCurvePointCoord(curveName, coordinate, pointNumber)
arguments:
  - name: curveName
    type: String
    text: The name of the curve.
  - name: coordinate
    type: String
    text: "Which value you want: `\"X\"`, `\"Y\"`, `\"Z\"`, `\"Angle\"`, `\"Radius\"` or `\"Height\"`."
  - name: pointNumber
    type: Number
    text: The number of the point on the curve.
returns:
  type: Number
  text: The coordinate of that point.
labels: [Documented]
manual: p. 1-95
---

## Notes

- `"X"`, `"Y"` and `"Z"` are Cartesian coordinates. `"Angle"`, `"Radius"` and `"Height"` are polar coordinates.
- The manual shows no loop index for this function, unlike for [`getActualCurvePointCoord`](/docs/reference/functions/getActualCurvePointCoord.md).
- **Documented:** The manual's example `getNominalCurvePointCoord("Curve1","X",12)` gives the X coordinate of nominal point 12 of the feature `Curve1` (p. 1-95).
- **Not verified:** The unit of `"Angle"`, and which alignment the coordinates refer to. The manual names the base alignment of the feature for `getActual`, `getNominal` and `measure` only (p. 1-83).
