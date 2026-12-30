---
name: getRackAssignment
group: CMM Access
task: Styli and probes
description: Gives you the active rack assignment.
calls:
  - getRackAssignment()
returns:
  type: unknown
  text: The active rack assignment.
labels: [Documented]
manual: p. 1-112
---

## Notes

- **Not verified:** The type of the result, and what it looks like. Look at it with [`display`](/docs/reference/functions/display.md) before your script uses it.
