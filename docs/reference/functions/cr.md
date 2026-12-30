---
name: cr
group: String Handling
task: Join and build Strings
description: Gives you a line break, to put between two texts.
calls:
  - cr()
returns:
  type: String
  text: A line break.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-65
---

## Example

```pcm
foo = "bar"
// Shows two lines: foo is bar, and then baz
message("foo is ", foo, cr(), "baz")
```

## Notes

- **Documented:** In [`message`](/docs/reference/functions/message.md), [`inquireText`](/docs/reference/functions/inquireText.md) and [`inquireNumber`](/docs/reference/functions/inquireNumber.md), `cr()` between two values starts a new line (2021 manual, pp. 1-68–1-70).
- **Observed in CALYPSO:** A line break counts as one character: `len(cr())` gave `1`.
- **Not verified:** Whether `cr()` also starts a new line in [`display`](/docs/reference/functions/display.md) or in a file that you write.
