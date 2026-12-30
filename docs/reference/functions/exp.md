---
name: exp
group: Mathematical Functions
task: Powers, roots and logarithms
description: Raises the number e to a power.
calls:
  - exp(value)
arguments:
  - name: value
    type: Number
    text: The power.
returns:
  type: Number
  text: The number e, about 2.718, raised to `value`.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-63–1-64
---

## Example

```pcm
foo = exp(0)            // foo is now 1
bar = round(exp(1), 3)  // bar is now 2.718
display(foo)
display(bar)
```

## Notes

- **Observed in CALYPSO:** As a *String*, the result can have a `d` at the end: `text(exp(0))` gave `1.0d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
- For the natural logarithm, use [`ln`](/docs/reference/functions/ln.md).
