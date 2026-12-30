---
name: inquire
group: Input / Output
task: Ask the operator
description: Asks the operator for a number in a dialog and returns it.
calls:
  - inquire(prompt)
arguments:
  - name: prompt
    type: String
    text: The text of the dialog.
returns:
  type: Number
  text: The number that the operator enters.
labels: [Documented]
manual: p. 1-67
---

## Notes

- **Documented:** CALYPSO has `inquire` only for compatibility. It corresponds to [`inquireNumber`](/docs/reference/functions/inquireNumber.md), so use that in a new script.
- **Not verified:** Whether you get `0` if the operator clicks **Cancel** or enters nothing, as with `inquireNumber`.
