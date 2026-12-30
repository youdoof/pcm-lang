---
name: inquireText
group: Input / Output
task: Ask the operator
description: Asks for text in a dialog and returns it.
calls:
  - inquireText(line, ...)
arguments:
  - name: line
    type: String
    text: What the dialog says. Add more with commas, and put `cr()` between two to start a new line.
returns:
  type: String
  text: What the operator typed.
labels: [Documented]
manual: p. 1-69
---

## Example

```pcm
foo = inquireText("Enter a word:")
display(foo)  // the word you entered
```

## Notes

- You get a *String*, even if the operator types a number. To ask for a *Number*, use [`inquireNumber`](/docs/reference/functions/inquireNumber.md).
- **Documented:** CALYPSO also runs your PCM when you enter it, so the dialog can open then. To open PCM dialogs only in CNC mode, tick **Open PCM dialogs in CNC mode only** under **Plan > Advanced > PCM-Test settings** (2021 manual, pp. 1-37–1-38).
- **Known from use:** The box accepts almost anything, so check the answer before you use it. [Ask for a value and check it](/site/content/guides/ask-for-a-value.md) shows how.
- **Not verified:** What you get when the operator clicks **Cancel**.
