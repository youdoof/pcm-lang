---
name: radArctan
group: Mathematical Functions
task: Angles in radians
description: Gives you the arc tangent of a number, as an angle in radians.
calls:
  - radArctan(value)
arguments:
  - name: value
    type: Number
    text: The number to take the arc tangent of.
returns:
  type: Number
  text: The angle, in radians.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = radArctan(1)
// about 0.7854, which is 45 degrees
display(foo)
```

## Notes

- To get the angle in degrees, use [`arctan`](/docs/reference/functions/arctan.md), or turn the result into degrees with [`deg`](/docs/reference/functions/deg.md).
