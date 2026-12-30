---
name: arccos
group: Mathematical Functions
task: Angles in degrees
description: Gives you the arc cosine of a number, as an angle in degrees.
calls:
  - arccos(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the arc cosine of.
returns:
  type: Number
  text: The angle, in degrees.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = arccos(0)  // foo is now 90
display(foo)
```

## Notes

- If you need the angle in radians, use [`radArccos`](/docs/reference/functions/radArccos.md).
- **Known from use:** The `value` must be from -1 to 1.
- **Not verified:** What you get if `value` is below -1 or above 1.
