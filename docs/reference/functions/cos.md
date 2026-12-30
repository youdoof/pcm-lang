---
name: cos
group: Mathematical Functions
task: Angles in degrees
description: Gives you the cosine of an angle in degrees.
calls:
  - cos(degrees)
arguments:
  - name: degrees
    type: Number
    text: The angle, in degrees.
returns:
  type: Number
  text: The cosine of the angle.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = cos(60)  // foo is now 0.5
display(foo)
```

## Notes

- If your angle is in radians, use [`cosRad`](/docs/reference/functions/cosRad.md).
