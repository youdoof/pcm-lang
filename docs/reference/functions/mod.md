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
foo = mod(7, 3)  // foo is now 1
```

A `0` looks like a real remainder, so check that you gave both values.

## Notes

- **Documented:** PCM has no operator for the remainder (p. 1-61), so use `mod`.
- **Observed in CALYPSO:** With one minus sign, the result had the sign of `divisor`: `mod(-7,3)` gave `2`, and `mod(7,-3)` gave `-2`. The manual does not say what happens with minus numbers.
- **Known from use:** `mod(foo, 2)` tells even from odd. If `foo` is a whole number of 0 or more, you get `0` for even and `1` for odd.
- **Not verified:** Whether `mod(7)` also causes an internal error. One came up near it, but the window does not name a line.
