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
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = sin(30)
display(foo)  // 0.5
```

## Notes

- If your angle is in radians, use [`sinRad`](/docs/reference/functions/sinRad.md).
- **Observed in CALYPSO:** The call `sin(0, 90)` gave `0`, the same as `sin(0)`. The result looks fine, so check what you pass.
- **Observed in CALYPSO:** Both `sin()` and `sin("zero")` gave `9999`.
- **Not verified:** Which of these calls show a warning.
