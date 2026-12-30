---
name: tan
group: Mathematical Functions
task: Angles in degrees
description: Gives you the tangent of an angle in degrees.
calls:
  - tan(degrees)
arguments:
  - name: degrees
    type: Number
    text: The angle, in degrees.
returns:
  type: Number
  text: The tangent of the angle.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = tan(45)  // foo is now 1
display(foo)
```

## Notes

- If your angle is in radians, use [`tanRad`](/docs/reference/functions/tanRad.md).
