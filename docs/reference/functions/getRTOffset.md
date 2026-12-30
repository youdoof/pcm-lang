---
name: getRTOffset
group: CMM Access
task: Rotary table
description: Gives you the offset between the rotary table position in the measurement plan and in machine coordinates.
calls:
  - getRTOffset()
returns:
  type: Number
  text: The difference between the relative position in the plan and the absolute position of the machine.
labels: [Documented]
manual: p. 1-113
---

## Notes

- **Not verified:** The unit of the *Number*, and which of the two positions is subtracted from the other.
