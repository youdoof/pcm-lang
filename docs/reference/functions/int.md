---
name: int
group: Mathematical Functions
task: Round and convert numbers
description: Gives you the whole-number part of a Number, without rounding.
calls:
  - int(value)
arguments:
  - name: value
    type: Number
    text: The Number to take the whole part of.
returns:
  type: Number
  text: The part of `value` before the decimal point.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = int(34.5674)  // foo is now 34, not 35
bar = int(-2.7)     // bar is now -2, not -3
display(foo)
display(bar)
```

## Notes

- `int` cuts the decimals off. To go to the nearest whole number, use [`round`](/docs/reference/functions/round.md).
- **Observed in CALYPSO:** With a minus number, `int` also drops the decimals: `int(-2.7)` gave `-2`. The manual shows no minus number.
