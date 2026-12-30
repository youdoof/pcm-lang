---
name: squared
group: Mathematical Functions
task: Powers, roots and logarithms
description: Multiplies a Number by itself.
calls:
  - squared(value)
arguments:
  - name: value
    type: Number
    text: The Number to square.
returns:
  type: Number
  text: "`value` times `value`."
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-63–1-64
---

## Example

```pcm
foo = squared(3)    // foo is now 9
bar = squared(1.5)  // bar is now 2.25
display(foo)
display(bar)
```

## Notes

- **Documented:** For other powers, use the operator `**` (p. 1-61).
- For the square root, use [`sqrt`](/docs/reference/functions/sqrt.md).
