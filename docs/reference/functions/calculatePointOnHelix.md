---
name: calculatePointOnHelix
group: Mathematical Functions
task: Points and vectors
description: Gives you a point on the surface of a cylinder or cone, or on a tapered thread.
calls:
  - calculatePointOnHelix(radius, index, lead, trapezoidAngle, coneAngle)
arguments:
  - name: radius
    type: Number
    text: The radius.
  - name: index
    type: Number
    text: The manual does not say what this counts.
  - name: lead
    type: Number
    text: The lead.
  - name: trapezoidAngle
    type: Number
    text: The trapezoid angle.
  - name: coneAngle
    type: Number
    text: The cone angle.
returns:
  type: Point
  text: A point with x, y and z values.
labels: [Documented, Known from use]
manual: p. 1-65
---

## Example

```pcm
foo = calculatePointOnHelix(10, 1, 2, 30, 0)
// The x value of the point
display(foo.x)
```

## Notes

- You will most likely use it for a 3D Curve, in the window called Parameter Data.
- **Documented:** The manual spells the name `calculatePointOnHelx`, without the i (p. 1-65).
- **Observed in CALYPSO:** The manual's spelling warned `Function: calculatePointOnHelx not defined`. Write `calculatePointOnHelix`.
- **Not verified:** What `index` counts, and which unit `trapezoidAngle` and `coneAngle` take.
