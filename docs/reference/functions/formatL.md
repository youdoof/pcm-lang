---
name: formatL
group: String Handling
task: Turn Numbers into Strings, and back
description: Rounds a Number to a set number of decimal places and gives it to you as a left-aligned String.
calls:
  - formatL(number, [length], [places])
arguments:
  - name: number
    type: Number
    text: The Number to turn into a String.
  - name: length
    type: Number
    text: The minimum number of characters, not counting the decimal point. A shorter result is filled with spaces on the right. Give `0` for no minimum.
  - name: places
    type: Number
    text: The number of decimal places. If you give only `number`, you get four.
returns:
  type: String
  text: The rounded Number, left-aligned, with spaces on the right if it is shorter than `length`.
labels: [Documented, Known from use]
manual: pp. 1-65–1-66
---

## Example

```pcm
foo = formatL(12.3456, 0, 2)
display(foo)  // 12.35

bar = formatL(12.3456, 10, 2)
display("|" + bar + "|")  // 12.35 with spaces after it, between the two bars
```

## Notes

- To set `places`, you have to give `length` too. With `0`, as in the first example, only `places` has an effect.
- `length` is a minimum, so a longer result is not cut off. The manual's `formatR(12345.67,10,6)` shows this: it gives all of `12345.670000`, and `formatL` has the same rule for `length`.
- For right alignment, use [`formatR`](/docs/reference/functions/formatR.md).
- **Not verified:** Whether the call works with `length` but without `places`, as the manual's syntax allows, and how many decimal places you get then.
- **Not verified:** Whether the decimal point counts toward `length`. The manual says it does not (p. 1-65), and its examples agree. If it does count, you get one space fewer, so test it before you line up columns.
