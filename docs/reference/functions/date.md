---
name: date
group: System Access
task: Date and time
description: Gives you today's date as a String, in your country's language.
calls:
  - date([format])
arguments:
  - name: format
    type: Number
    text: "`1` or `2` for another way to write the date. If you leave it out, you get the date in words."
returns:
  type: String
  text: Today's date.
labels: [Documented, Known from use]
manual: p. 1-120
---

## Example

```pcm
foo = date()
display(foo)  // such as 7 December 2003
```

## Notes

- **Documented:** The manual shows only `date()`, with nothing in the parentheses. Its example is `7 December 2003`.
- **Known from use:** `date(1)` gives the day, the month and the year as numbers, in that order, with periods between them.
- The words can change with the language. So don't cut the day or the month out of the *String* by position.
- **Not verified:** Whether `date(1)` puts a zero in front of a day or month below 10, and what `date(2)` looks like.
