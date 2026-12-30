---
name: inquireNumber
group: Input / Output
task: Ask the operator
description: Asks the operator for a number in a dialog and returns it.
calls:
  - inquireNumber(line, ...)
arguments:
  - name: line
    type: String or Number
    text: What the dialog says. Add more with commas, such as a `cr()` to start a new line or a number to show.
returns:
  type: Number
  text: The number the operator types.
labels: [Documented]
manual: pp. 1-68–1-69
---

## Example

```pcm
foo = inquireNumber("Enter a number:")
display(foo)  // the number you entered
```

## Notes

- **Documented:** You can show a value in the question, as the manual does with `inquireNumber("Last value was: ", number, cr(), "Enter new number:")` (2021 manual, p. 1-68).
- **Documented:** CALYPSO also runs your PCM when you enter it, so the dialog can open then. To open PCM dialogs only in CNC mode, tick **Open PCM dialogs in CNC mode only** under **Plan > Advanced > PCM-Test settings** (pp. 1-37–1-38).
- **Known from use:** You get `0` if the operator clicks **Cancel** or leaves the box empty. Something that is not a number can give `0` too. So don't let `0` be a valid answer, because you can't tell it from these.
