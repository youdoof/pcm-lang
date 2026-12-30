---
name: abs
group: Mathematical Functions
task: Round and convert numbers
description: Gives you a Number without its minus sign.
calls:
  - abs(value)
arguments:
  - name: value
    type: Number
    text: The Number whose sign you want to drop.
returns:
  type: Number
  text: "The absolute value of `value`: how far it is from 0."
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = abs(-35.335)  // foo is now 35.335
bar = abs(3 - 5)    // bar is now 2
display(foo)
display(bar)
```

## Notes

- **Observed in CALYPSO:** As a *String*, the result can have a `d` at the end: `text(abs(-35.335))` gave `35.335d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
