---
name: sign
group: Mathematical Functions
task: Round and convert numbers
description: Multiplies a Number by the sign of a value, and counts zero as positive.
calls:
  - sign([number], value)
arguments:
  - name: number
    type: Number
    text: The Number that gets the sign. If you leave it out, `1` is used.
  - name: value
    type: Number
    text: The Number whose sign counts.
returns:
  type: Number
  text: "`number` if `value` is 0 or more, and `number` times `-1` if `value` is below 0."
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = sign(-12)       // foo is now -1
bar = sign(-12, -34)  // bar is now 12
display(foo)
display(bar)
```

## Notes

- With one value, you get `1` or `-1`, and `0` counts as positive. If `0` should give `0`, use [`signWithZero`](/docs/reference/functions/signWithZero.md).
- With two values, a minus sign on `number` counts too: two minus signs make a plus, as in the second line above.
