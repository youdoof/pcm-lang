---
name: millisecondClockValue
group: System Access
task: Date and time
description: Reads the millisecond counter of CALYPSO, so you can measure time in milliseconds.
calls:
  - millisecondClockValue()
returns:
  type: unknown
  text: The current value of the counter.
labels: [Documented]
manual: p. 1-120
---

## Notes

- **Not verified:** When the counter starts, and which type the value has. The manual does not say.
