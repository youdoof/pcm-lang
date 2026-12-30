---
name: arcsin
group: Mathematical Functions
task: Angles in degrees
description: Gives you the arc sine of a number, as an angle in degrees.
calls:
  - arcsin(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the arc sine of.
returns:
  type: Number
  text: The angle, in degrees.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = arcsin(1)  // foo is now 90
display(foo)
```

## Notes

- If you need the angle in radians, use [`radArcsin`](/docs/reference/functions/radArcsin.md).
- **Observed in CALYPSO:** The call `text(arcsin(1))` gave `90.0d`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Known from use:** The `value` must be from -1 to 1.
- **Not verified:** What you get if `value` is below -1 or above 1.
