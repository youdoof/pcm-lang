---
name: bitXor
group: Mathematical Functions
task: Bits
description: Returns the bitwise exclusive OR of two whole numbers.
calls:
  - bitXor(number1, number2)
arguments:
  - name: number1
    type: Number
    text: The first whole number.
  - name: number2
    type: Number
    text: The second whole number.
returns:
  type: Number
  text: The bitwise exclusive OR of the two.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-63
---

## Notes

- **Observed in CALYPSO:** `bitXor(12,4)` gave `8`, as in the manual.
- **Not verified:** What you get with a number that has decimals, or with a negative one. The manual describes these functions for whole numbers.
