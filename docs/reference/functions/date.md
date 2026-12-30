---
name: date
group: System Access
task: Date and time
description: Gives you today's date as a String, written for your country's language.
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
- If you need a date for a file name, look at what your computer gives first. The format can change with the language.
- **Not verified:** Whether `date(1)` puts a zero in front of a day or month below 10, and what `date(2)` looks like.
