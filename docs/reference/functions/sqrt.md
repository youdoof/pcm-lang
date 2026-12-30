---
name: sqrt
group: Mathematical Functions
task: Powers, roots and logarithms
description: Gives you the square root of a Number.
calls:
  - sqrt(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the root of.
returns:
  type: Number
  text: The square root of `value`.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-63–1-64
---

## Example

```pcm
foo = sqrt(225)  // foo is now 15
// 9 + 16 is 25, so bar is now 5
bar = sqrt(squared(3) + squared(4))
display(foo)
display(bar)
```

## Notes

- **Observed in CALYPSO:** As a *String*, the result can have a `d` at the end: `text(sqrt(225))` gave `15.0d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** What you get for a number below `0`.
