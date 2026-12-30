---
name: actCalypsoWindowName
group: System Access
task: CALYPSO itself
description: Gives you the name that the CALYPSO window has in Windows.
calls:
  - actCalypsoWindowName()
returns:
  type: unknown
  text: The name of the CALYPSO window.
labels: [Documented]
manual: p. 1-119
---

## Notes

- **Documented:** Another program, such as HOLOS, can use the name to minimize the window, for example.
- **Not verified:** Whether you write it with `()`, and which type the name has. The manual’s syntax line has no parentheses, and its text gives no type.
