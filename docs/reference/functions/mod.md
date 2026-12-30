---
name: mod
group: Mathematical Functions
task: Round and convert numbers
description: Gives you the remainder of a division.
calls:
  - mod(dividend, divisor)
arguments:
  - name: dividend
    type: Number
    text: The Number to divide.
  - name: divisor
    type: Number
    text: The Number to divide by.
returns:
  type: Number
  text: What is left over after the division.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = mod(22, 8)  // foo is now 6: 8 fits twice, 6 is left
display(foo)
```

## Common mistake

```pcm
// Wrong: the Number to divide by is missing
foo = mod(7)  // foo is now 0

// Right
foo = mod(22, 8)  // foo is now 6
```

A `0` looks like a real remainder, so check that you gave both values.

## Notes

- **Documented:** PCM has no operator for the remainder (p. 1-61), so use `mod`.
- **Observed in CALYPSO:** With one minus sign, the result had the sign of `divisor`: `mod(-7,3)` gave `2`, and `mod(7,-3)` gave `-2`. The manual does not say what happens with minus numbers.
- **Known from use:** To tell even from odd, divide a whole number of 0 or more by 2: the remainder is `0` for even and `1` for odd.
- **Not verified:** Whether `mod(7)` also brings up an error window. One came up in that part of the test, but it names no line.
- **Not verified:** What you get if `divisor` is `0`.
