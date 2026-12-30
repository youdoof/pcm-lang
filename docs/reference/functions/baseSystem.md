---
name: baseSystem
group: Measurement Functions
task: Alignments and CAD corners
description: Reads a value of the base alignment, such as its `x` value or an angle.
calls:
  - baseSystem().attribute
returns:
  type: Number
  text: The value of the attribute you ask for.
labels: [Documented, Known from use]
manual: pp. 1-83–1-84
---

## Example

<!-- docscheck-expect: 2: advisory [external-parameter-read] -->

```pcm
foo = baseSystem().x
display(foo)  // the x value of the base alignment
```

## Notes

- The attributes are `x`, `y`, `z`, `valueA`, `euler1`, `euler2` and `euler3`.
- The three `euler` values are in radians. Use [`deg`](/docs/reference/functions/deg.md) to turn one into degrees.
- **Documented:** The plane angle of the base alignment, in degrees, is `(euler1 - euler3) * 180 / pi` (2021 manual, p. 1-84).
- **Known from use:** `valueA` is the value called delta in the default printout.
- For the difference between the last two iterations of an alignment, use [`differenceSystem`](/docs/reference/functions/differenceSystem.md).
