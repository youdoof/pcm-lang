---
name: ln
group: Mathematical Functions
task: Powers, roots and logarithms
description: Gives you the natural logarithm of a Number.
calls:
  - ln(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the logarithm of.
returns:
  type: Number
  text: The logarithm of `value` to the base e.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = ln(1)  // foo is now 0
display(foo)
```

## Notes

- For base 10, use [`log`](/docs/reference/functions/log.md).
- **Observed in CALYPSO:** As a *String*, the result can have a `d` at the end: `text(ln(1))` gave `0.0d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** What you get for `0` or a number below `0`.
