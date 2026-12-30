---
name: getRTOffset
group: CMM Access
task: Rotary table
description: Gives you the offset between the rotary table position in the measurement plan and in machine coordinates.
calls:
  - getRTOffset()
returns:
  type: unknown
  text: The difference between the relative position in the plan and the absolute position of the machine.
labels: [Documented]
manual: p. 1-113
---

## Notes

- **Not verified:** The type of the result, its unit, and which of the two positions is subtracted from the other.
