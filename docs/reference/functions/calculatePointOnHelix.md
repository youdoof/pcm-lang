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

- Its typical place is a 3D Curve, in the window called Parameter Data.
- Write `calculatePointOnHelix`, with an i before the x. The manual leaves the i out (p. 1-65).
- **Observed in CALYPSO:** The manual's spelling, `calculatePointOnHelx`, gave the warning `Function: calculatePointOnHelx not defined`.
- **Not verified:** What `index` counts, and which unit `trapezoidAngle` and `coneAngle` take.
