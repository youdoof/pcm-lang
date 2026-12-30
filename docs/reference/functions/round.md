---
name: round
group: Mathematical Functions
task: Round and convert numbers
description: Rounds a Number to a set number of decimal places.
calls:
  - round(value, [places])
arguments:
  - name: value
    type: Number
    text: The Number to round.
  - name: places
    type: Number
    text: How many decimal places to keep. If you leave it out, you get a whole number.
returns:
  type: Number
  text: The rounded Number.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = round(35.335, 2)  // foo is now 35.34
bar = round(2.5)        // bar is now 3
display(foo)
display(bar)
```

## Notes

- To cut the decimals off without rounding, use [`int`](/docs/reference/functions/int.md).
- **Observed in CALYPSO:** These halves went away from zero: `round(2.5)` gave `3`, `round(-2.5)` gave `-3`, and `round(0.125,2)` gave `0.13`. The manual does not say which way a half goes.
- **Observed in CALYPSO:** Rounding does not decide how the Number looks as a *String*. `pi` rounded to 5 places showed as `3.141590000000000` with `text`, and `text(round(35.335,2))` gave `35.34d`. To choose how it looks, use [`formatL`](/docs/reference/functions/formatL.md).
- **Observed in CALYPSO:** Give no more than two values: `round(1,1,2)`, shown as a *String*, was the name of an internal object and not a *Number*.
