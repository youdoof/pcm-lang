---
name: arctan
group: Mathematical Functions
task: Angles in degrees
description: Gives you the arc tangent of a number, as an angle in degrees.
calls:
  - arctan(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the arc tangent of.
returns:
  type: Number
  text: The angle, in degrees.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = arctan(1)  // foo is now 45
display(foo)
```

## Notes

- If you need the angle in radians, use [`radArctan`](/docs/reference/functions/radArctan.md).
- If you have the two Numbers of a quotient, [`arctan2`](/docs/reference/functions/arctan2.md) takes both.
- **Observed in CALYPSO:** The call `text(arctan(1))` gave `45.0d`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
