---
name: differenceSystem
group: Measurement Functions
task: Alignments and CAD corners
description: Gives you how much one value of an iterative alignment changed between its last two iterations.
calls:
  - differenceSystem().attribute
returns:
  type: Number
  text: The difference between the last two values of the attribute you name after the dot.
labels: [Documented]
manual: pp. 1-85–1-86
---

## Notes

- The attribute is `x`, `y`, `z`, `valueA`, `euler1`, `euler2` or `euler3`. See [Attributes](/docs/reference/attributes.md#base-alignment-and-iterative-alignment).
- The three `euler` differences are in radians.
- The manual does not say what `valueA` measures.
- **Documented:** For the plane angle of the alignment, the manual gives `(euler1 - euler3) * 180 / π` (p. 1-86). It does not say whether `euler1` and `euler3` are the differences that this function gives you.
