---
name: text
group: String Handling
task: Join and build Strings
description: Turns values into Strings and joins them into one.
calls:
  - text(value1, [value2], [value3])
arguments:
  - name: value1
    type: String, Number or Boolean
    text: The first value.
  - name: value2
    type: String, Number or Boolean
    text: A value to add after the first one. Leave it out if you have only one.
  - name: value3
    type: String, Number or Boolean
    text: A value to add after the second one. Leave it out if you have only two.
returns:
  type: String
  text: All the values in one String, with nothing between them.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
---

## Example

```pcm
foo = 42
display(text("foo=", foo))  // foo=42
display("bar" + text(foo))  // bar42
```

## Notes

- **Observed in CALYPSO:** A decimal does not always look the way you wrote it. `text(2.5)` gave `2.5d`. With `foo = 7/2`, `text(foo)` gave `3.500000000000000`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md) and choose the number of decimal places.
- **Documented:** Use `text` to make a parameter name from a *String* and a *Number*. The manual (p. 1-96) does this with `"diameter" + text(i)` and gives the result to [`getParameterNamed`](/docs/reference/functions/getParameterNamed.md).
- **Known from use:** A value can also be a *List*. You get a line break after each item.
- **Not verified:** Whether `text` takes more than three values. The manual shows three at most. You can join more with `+`.
