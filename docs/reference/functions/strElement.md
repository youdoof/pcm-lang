---
name: strElement
group: String Handling
task: Search and cut Strings
description: Splits a String at a separator and gives you one of the pieces.
calls:
  - strElement(index, separator, string)
arguments:
  - name: index
    type: Number
    text: Which piece you want. The first one is number 1.
  - name: separator
    type: String
    text: The one character that stands between the pieces.
  - name: string
    type: String
    text: The String to split.
returns:
  type: String
  text: The piece you asked for, without the separators around it.
labels: [Documented, Known from use]
manual: p. 1-66
---

## Example

```pcm
foo = "foo,bar,baz"
display(strElement(2, ",", foo))  // bar
```

## Common mistake

```pcm
// Wrong
foo = strElement("a", "b", 1)  // a warning, and foo gets no value

// Right
foo = strElement(1, "b", "abc")  // a
```

The number comes first and the *String* to split comes last.

## Notes

- **Observed in CALYPSO:** The wrong line above gave the warning `Incorrect parameter type - text expected.` Reading `foo` later gave another warning and `9999`.
- **Known from use:** Use a single character as `separator`. A longer one gives odd pieces.
- **Not verified:** The result of the manual's second example (p. 1-66), `strElement(4,"e","here,we,are,again")`. The manual prints `ar`, but if you split at every `e`, the fourth piece is `,ar`, with a comma.
- **Not verified:** What you get if `index` is higher than the number of pieces.
