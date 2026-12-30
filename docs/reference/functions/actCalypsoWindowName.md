---
name: actCalypsoWindowName
group: System Access
task: CALYPSO itself
description: Gives you the name that the CALYPSO window has in Windows.
calls:
  - actCalypsoWindowName()
returns:
  type: String
  text: The name of the CALYPSO window.
labels: [Documented]
manual: p. 1-119
---

## Notes

- **Documented:** With the name, another program can for example minimize the window. The manual names HOLOS.
- **Not verified:** Whether you write it with `()`. The manual’s syntax line has none.
