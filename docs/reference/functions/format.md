---
name: format
group: String Handling
task: Turn Numbers into Strings, and back
description: Turns a Number into a String.
calls:
  - format(number)
arguments:
  - name: number
    type: Number
    text: The Number to turn into a String.
returns:
  type: String
  text: The characters of the Number, such as `"42"` for `42`.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
foo = format(42)
display("foo" + foo)  // foo42
```

## Notes

- **Documented:** Write a decimal with a point, as in `format(32.5)`. The manual's own example (p. 1-66), `format(3278,45)`, has a decimal comma, but its syntax rules (p. 1-60) ask for a point and use the comma between arguments. The manual breaks its own rule here.
- To choose the number of decimal places, use [`formatL`](/docs/reference/functions/formatL.md) or [`formatR`](/docs/reference/functions/formatR.md).
- **Not verified:** How many decimal places `format` shows for a decimal such as `2.5`, and whether it adds other characters.
