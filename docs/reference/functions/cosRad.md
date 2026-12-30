---
name: cosRad
group: Mathematical Functions
task: Angles in radians
description: Gives you the cosine of an angle in radians.
calls:
  - cosRad(radians)
arguments:
  - name: radians
    type: Number
    text: The angle, in radians.
returns:
  type: Number
  text: The cosine of the angle.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = cosRad(rad(60))
display(foo)  // about 0.5
```

## Notes

- If your angle is in degrees, use [`cos`](/docs/reference/functions/cos.md), or turn the angle into radians with [`rad`](/docs/reference/functions/rad.md), as the example does.
