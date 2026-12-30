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
foo = max(3, 9)
display(foo)  // 9

bar = max(-9, -3)
display(bar)  // -3
```

## Notes

- **Observed in CALYPSO:** The call `text(max(0, .5))` gave `0.500000000000000`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** Whether you can pass a [*List*](/docs/reference/functions/list.md) instead of separate values. The manual shows only separate values.
