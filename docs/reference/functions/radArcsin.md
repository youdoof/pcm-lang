---
name: radArcsin
group: Mathematical Functions
task: Angles in radians
description: Gives you the arc sine of a number, as an angle in radians.
calls:
  - radArcsin(value)
arguments:
  - name: value
    type: Number
    text: The number to take the arc sine of. From -1 to 1.
returns:
  type: Number
  text: The angle, in radians.
labels: [Documented, Known from use]
manual: p. 1-62
---

## Example

```pcm
foo = radArcsin(1)
// about 1.5708, which is 90 degrees
display(foo)
```

## Notes

- To get the angle in degrees, use [`arcsin`](/docs/reference/functions/arcsin.md), or turn the result into degrees with [`deg`](/docs/reference/functions/deg.md).
- `value` has to be from -1 to 1.
- **Not verified:** What you get if `value` is less than -1 or more than 1.
