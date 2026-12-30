---
name: tanRad
group: Mathematical Functions
task: Angles in radians
description: Gives you the tangent of an angle in radians.
calls:
  - tanRad(radians)
arguments:
  - name: radians
    type: Number
    text: The angle, in radians.
returns:
  type: Number
  text: The tangent of the angle.
labels: [Documented]
manual: p. 1-62
---

## Example

```pcm
foo = tanRad(rad(45))
display(foo)  // about 1
```

## Notes

- If your angle is in degrees, use [`tan`](/docs/reference/functions/tan.md), or turn the angle into radians with [`rad`](/docs/reference/functions/rad.md), as the example does.
