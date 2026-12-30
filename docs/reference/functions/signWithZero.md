---
name: signWithZero
group: Mathematical Functions
task: Round and convert numbers
description: Multiplies a Number by the sign of a value, and gives 0 when that value is 0.
calls:
  - signWithZero([number], value)
arguments:
  - name: number
    type: Number
    text: The Number that gets the sign. If you leave it out, `1` is used.
  - name: value
    type: Number
    text: The Number whose sign counts.
returns:
  type: Number
  text: "`number` if `value` is above 0, `0` if `value` is 0, and `number` times `-1` if `value` is below 0."
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = signWithZero(7, -2)  // foo is now -7
bar = signWithZero(5, 0)   // bar is now 0
display(foo)
display(bar)
```

## Notes

- With one value, you get `1`, `0` or `-1`. If `0` should count as positive, use [`sign`](/docs/reference/functions/sign.md).
