---
name: max
group: Mathematical Functions
task: Compare values
description: Gives you the largest of the Numbers you pass.
calls:
  - max(value, ...)
arguments:
  - name: value
    type: Number
    text: The Numbers to compare, with commas between them.
returns:
  type: Number
  text: The largest of the values.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = max(3, 9)    // foo is now 9
bar = max(-9, -3)  // bar is now -3
display(foo)
display(bar)
```

## Notes

- **Observed in CALYPSO:** After `foo = max(0, .5)`, `text(foo)` gave `0.500000000000000`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** Whether you can pass a [*List*](/docs/reference/functions/list.md) instead of separate values. The manual shows only separate values.
