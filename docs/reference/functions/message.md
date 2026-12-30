---
name: message
group: Input / Output
task: Show something
description: Shows one or more values in a message window with an OK button.
calls:
  - message(value, ...)
arguments:
  - name: value
    type: Any
    text: What to show. Put `cr()` between two values to start a new line.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-70
---

## Example

```pcm
foo = 42
bar = "baz"
message("foo is ", foo, cr(), "bar is ", bar)
```

## Notes

- **Observed in CALYPSO:** `message("a)")` opened a window titled **PCM-User message** that showed `a)`, with an **OK** button.
- To look at a value without an **OK** button to click, use [`display`](/docs/reference/functions/display.md).
- **Known from use:** A script gets no sign of whether **OK** was clicked or the window was closed.
