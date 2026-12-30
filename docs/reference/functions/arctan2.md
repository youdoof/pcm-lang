---
name: arctan2
group: Mathematical Functions
task: Angles in degrees
description: Gives you the arc tangent of one Number divided by another, in degrees.
calls:
  - arctan2(dividend, divisor)
arguments:
  - name: dividend
    type: Number
    text: The Number to be divided.
  - name: divisor
    type: Number
    text: The Number to divide by.
returns:
  type: Number
  text: The angle, in degrees.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = arctan2(1, 1)   // foo is now 45
bar = arctan2(1, -1)  // bar is now -45
display(foo)
display(bar)
```

## Notes

- **Observed in CALYPSO:** The call `arctan2(1, -1)` gave `-45`, not 135.
- `arctan2(-1, 1)` and `arctan2(1, -1)` have the same quotient, so by the manual's definition they give the same angle. The same goes for `arctan2(-1, -1)` and `arctan2(1, 1)`. So the angle can't tell you which Number was negative, or whether both were.
- **Observed in CALYPSO:** Give both values: `arctan2(1)` gave `9999`.
- If you need the angle in radians, use [`radArctan2`](/docs/reference/functions/radArctan2.md).
- **Observed in CALYPSO:** The call `text(arctan2(1, 1))` gave `45.0d`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** What you get if `divisor` is 0.
- **Not verified:** Whether `arctan2(1)` also causes an internal error. One came up near it, but the window does not name a line.
