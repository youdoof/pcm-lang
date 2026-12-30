---
name: dateInNumbers
group: System Access
task: Date and time
description: Gives you today's date written in figures.
calls:
  - dateInNumbers()
returns:
  type: String
  text: Today's date in figures.
labels: [Documented]
manual: p. 1-120
---

## Example

```pcm
foo = dateInNumbers()
display(foo)  // such as 12/07/03
```

## Notes

- The manual calls the result numerical values, but its example is one *String*, `12/07/03`.
- **Documented:** A date with slashes makes trouble in a file name: the slashes create folders that you did not want (2021 manual, p. 1-123).
- **Known from use:** For a file name, use [`dateAndTime(2)`](/docs/reference/functions/dateAndTime.md) instead. It gives the time too.
- **Not verified:** How your computer writes this date: the order of day, month and year, the character between them, and any zeros.
