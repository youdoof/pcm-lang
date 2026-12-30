---
name: getRTPosition
group: CMM Access
task: Rotary table
description: Gives you the last position of the rotary table, as a relative value.
calls:
  - getRTPosition()
returns:
  type: Number
  text: The last position of the rotary table.
labels: [Documented]
manual: p. 1-113
---

## Notes

- The value is relative, for features in the measurement plan. For the position in machine coordinates, use [`getRTPositionCMM`](/docs/reference/functions/getRTPositionCMM.md). The difference between the two is what [`getRTOffset`](/docs/reference/functions/getRTOffset.md) gives.
- **Documented:** The manual says that this relative value can be set, but does not say how (p. 1-113).
- **Not verified:** The unit of the *Number*.
