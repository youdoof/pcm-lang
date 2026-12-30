---
name: sin
group: Mathematical Functions
task: Angles in degrees
description: Gives you the sine of an angle in degrees.
calls:
  - sin(degrees)
arguments:
  - name: degrees
    type: Number
    text: The angle, in degrees.
returns:
  type: Number
  text: The sine of the angle.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = sin(30)  // foo is now 0.5
display(foo)
```

## Notes

- If your angle is in radians, use [`sinRad`](/docs/reference/functions/sinRad.md).
- **Observed in CALYPSO:** Give exactly one *Number*. In a script that had also set a parameter named `sin`, `sin()` and `sin("zero")` gave `9999`, and `sin(0, 90)` gave `0`. That `0` looks like a real result. In the same script, `sin(0)` gave `0` too.
- **Not verified:** Whether the three wrong calls give the same in a script without a parameter named `sin`.
- **Not verified:** Whether they also cause an internal error. Several came up near them, but the windows do not name a line.
