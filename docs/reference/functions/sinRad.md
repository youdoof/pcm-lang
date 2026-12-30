---
name: sinRad
group: Mathematical Functions
task: Angles in radians
description: Gives you the sine of an angle in radians.
calls:
  - sinRad(radians)
arguments:
  - name: radians
    type: Number
    text: The angle, in radians.
returns:
  type: Number
  text: The sine of the angle.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = sinRad(rad(30))
display(foo)  // about 0.5
```

## Notes

- If your angle is in degrees, use [`sin`](/docs/reference/functions/sin.md), or turn the angle into radians with [`rad`](/docs/reference/functions/rad.md), as the example does.
