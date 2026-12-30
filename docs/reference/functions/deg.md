---
name: deg
group: Mathematical Functions
task: Angles in degrees
description: Turns an angle in radians into decimal degrees.
calls:
  - deg(radians)
arguments:
  - name: radians
    type: Number
    text: The angle, in radians.
returns:
  type: Number
  text: The angle in decimal degrees.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = deg(0.7853981)
display(formatL(foo, 0, 6))  // 44.999996
```

## Notes

- [`arcsin`](/docs/reference/functions/arcsin.md), [`arccos`](/docs/reference/functions/arccos.md), [`arctan`](/docs/reference/functions/arctan.md) and [`arctan2`](/docs/reference/functions/arctan2.md) give degrees already. Don't put `deg` around them.
- To go from degrees to radians, use [`rad`](/docs/reference/functions/rad.md).
- **Observed in CALYPSO:** The call `text(round(deg(rad(180)), 6))` gave `180.0d`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
