---
name: log
group: Mathematical Functions
task: Powers, roots and logarithms
description: Gives you the base-10 logarithm of a Number.
calls:
  - log(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the logarithm of.
returns:
  type: Number
  text: The logarithm of `value` to the base 10.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = log(10000)  // foo is now 4
display(foo)
```

## Notes

- `log` uses base 10. For the natural logarithm, use [`ln`](/docs/reference/functions/ln.md).
- **Observed in CALYPSO:** As a *String*, the result can have a `d` at the end: `text(log(10000))` gave `4.0d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** What you get for `0` or a number below `0`.
