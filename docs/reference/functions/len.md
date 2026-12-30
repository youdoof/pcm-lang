---
name: len
group: String Handling
task: Search and cut Strings
description: Counts the characters in a String.
calls:
  - len(string)
arguments:
  - name: string
    type: String
    text: The String to measure.
returns:
  type: Number
  text: The number of characters.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
foo = "foo bar"
display(len(foo))  // 7, because the space counts too
```

## Notes

- **Observed in CALYPSO:** A line break from [`cr`](/docs/reference/functions/cr.md), a quotation mark from [`qm`](/docs/reference/functions/qm.md) and a tab each count as one character.
- **Observed in CALYPSO:** If a *String* in quotes inside the call has a `(` without its `)`, the call can fail. `foo = len("a(b")` warned that a bracket is missing, and `foo` got no value. Reading `foo` later gave another warning and `9999`. `len("a)")` gave a warning too, but the right number, `2`.
- **Known from use:** With a *List*, `len` counts the items.
- **Known from use:** The attribute `.size` gives the same number, as in `foo.size`.
