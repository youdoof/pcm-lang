---
name: display
group: Input / Output
task: Show something
description: Shows values in a window without stopping the CNC run.
calls:
  - display(value, ...)
arguments:
  - name: value
    type: Any
    text: What to show. Several values are joined with nothing between them, so add a `" "` or a `cr()` where you need one. Three special *Strings* are commands, listed below.
labels: [Documented, Known from use]
manual: p. 1-67
---

## Example

```pcm
foo = 42
display("foo is " + foo)  // foo is 42
```

## Notes

- **Documented:** Each call with something to show opens a new window (2021 manual, p. 1-67).
- **Documented:** `display("#displayCLOSE")` closes all of these windows (p. 1-67).
- **Documented:** After `display("#displayOFF")`, CALYPSO ignores every `display` until `display("#displayON")`. This switches off all your test output with one line (p. 1-67).
- **Known from use:** If a call holds one of these three *Strings*, anything else in the same call is not shown. Give the command a line of its own.
- For a window with an **OK** button, use [`message`](/docs/reference/functions/message.md).
