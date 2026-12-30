---
name: min
group: Mathematical Functions
task: Compare values
description: Gives you the smallest of the Numbers you pass.
calls:
  - min(value, ...)
arguments:
  - name: value
    type: Number
    text: The Numbers to compare, with commas between them.
returns:
  type: Number
  text: The smallest of the values.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = min(3, 9)  // foo is now 3
display(foo)
```

## Notes

- **Observed in CALYPSO:** After `foo = min(1e-5, 2)`, `text(foo)` gave `0.000010000000000`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** Whether you can pass a [*List*](/docs/reference/functions/list.md) instead of separate values. The manual shows only separate values.
