---
name: dateAndTime
group: System Access
task: Date and time
description: Gives you the computer's date and time as one String.
calls:
  - dateAndTime([format])
arguments:
  - name: format
    type: Number
    text: "`1` or `2` for another way to write them. You can leave it out."
returns:
  type: String
  text: The date and the time.
labels: [Documented, Known from use]
manual: p. 1-120
---

## Example

```pcm
foo = dateAndTime()
display(foo)  // such as March 4, 2031  2:45:30 pm
```

## Notes

- **Documented:** The manual shows only `dateAndTime()`, with nothing in the parentheses. The system decides the format.
- **Observed in CALYPSO:** `dateAndTime()` gave the month in words, then the day and the year, then the time with `am` or `pm`.
- **Known from use:** If you want the date and time in a file name, use `dateAndTime(2)`. What it gives is safe there.
- **Not verified:** What exactly `dateAndTime(1)` and `dateAndTime(2)` look like.
