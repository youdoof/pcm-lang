---
name: inquirePasswordText
group: Input / Output
task: Ask the operator
description: Asks for text in a dialog that hides what is typed, and returns the text input by the user.
calls:
  - inquirePasswordText(title)
arguments:
  - name: title
    type: String
    text: The text in the title bar of the dialog.
returns:
  type: String
  text: What the operator typed.
labels: [Documented]
manual: p. 1-69
---

## Example

```pcm
foo = inquirePasswordText("Enter a password:")
display(foo)  // what you typed, no longer hidden
```

## Notes

- The dialog shows asterisks instead of what is typed, but your script gets the plain *String*. Whatever shows or saves that *String* shows the password.
- **Documented:** The manual says only that the input is masked, not that it is encrypted (2021 manual, p. 1-69).
- **Documented:** CALYPSO also runs your PCM when you enter it, so the dialog can open then. To open PCM dialogs only in CNC mode, tick **Open PCM dialogs in CNC mode only** under **Plan > Advanced > PCM-Test settings** (pp. 1-37–1-38).
- **Known from use:** You can give more than one *String*, with commas between them, and they are joined.
- **Not verified:** What you get when the operator clicks **Cancel**.
