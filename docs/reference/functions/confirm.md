---
name: confirm
group: Input / Output
task: Ask the operator
description: Asks a yes-or-no question and returns `true` for Yes and `false` for No.
calls:
  - confirm(question)
arguments:
  - name: question
    type: String
    text: The question to show.
returns:
  type: Boolean
  text: "`true` if the operator clicks Yes, `false` for No."
labels: [Documented]
manual: pp. 1-66–1-67
---

## Example

```pcm
foo = confirm("Do you want to see bar?")
display(foo)  // true if you clicked Yes, false if you clicked No
```

## Notes

- **Documented:** CALYPSO also runs your PCM when you enter it, so the question can open then. To open PCM dialogs only in CNC mode, tick **Open PCM dialogs in CNC mode only** under **Plan > Advanced > PCM-Test settings** (2021 manual, pp. 1-37–1-38).
- **Known from use:** You can give more than one *String*, with commas between them, and they are joined into one question.
