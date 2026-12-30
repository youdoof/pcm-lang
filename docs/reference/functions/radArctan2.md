---
name: radArctan2
group: Mathematical Functions
task: Angles in radians
description: Gives you the arc tangent of one number divided by another, as an angle in radians.
calls:
  - radArctan2(dividend, divisor)
arguments:
  - name: dividend
    type: Number
    text: The number on top of the division.
  - name: divisor
    type: Number
    text: The number to divide by.
returns:
  type: Number
  text: The angle, in radians.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = radArctan2(16, 16)
// about 0.7854, which is 45 degrees
display(foo)
```

## Notes

- To get the angle in degrees, use [`arctan2`](/docs/reference/functions/arctan2.md), or turn the result into degrees with [`deg`](/docs/reference/functions/deg.md).
- **Documented:** The function works on the quotient of the two numbers (p. 1-62). `radArctan2(1, -1)` and `radArctan2(-1, 1)` have the same quotient, -1, so the result can't tell you which of your two numbers was negative.
- **Not verified:** What you get if `divisor` is `0`.
