---
name: val
group: String Handling
task: Turn Numbers into Strings, and back
description: Turns a String that holds a number into a Number.
calls:
  - val(string)
arguments:
  - name: string
    type: String
    text: The String to turn into a Number. The decimal separator can be a point or a comma.
returns:
  type: Number
  text: The Number that the String stands for.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
---

## Example

```pcm
foo = val("3,75")  // foo is now the Number 3.75
display(foo > 3)   // true
```

## Notes

- **Observed in CALYPSO:** A *String* and a *Number* with the same digits are not equal: `"5" == 5` gave `false`. Use `val` on the *String* before you compare.
- **Observed in CALYPSO:** If the value is already a *Number*, it stays the same: `val(7)` gave `7`.
- **Observed in CALYPSO:** The *Number* can have a `d` at the end when you turn it back into a *String*: `text(val("3,75"))` gave `3.75d`. If people will read it, use [`formatL`](/docs/reference/functions/formatL.md).
- **Documented:** The manual (p. 1-119) uses `val` to turn a *String* into a *Number* after it read the *String* from a file with [`readListFile`](/docs/reference/functions/readListFile.md).
- **Known from use:** Each item from `readListFile` is a *String*, so use `val` if you need a *Number*.
- **Not verified:** What you get if the *String* does not hold a number, such as `"foo"`.
