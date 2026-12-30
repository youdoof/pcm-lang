---
name: getRTPositionCMM
group: CMM Access
task: Rotary table
description: Gives you the position of the rotary table in absolute machine coordinates.
calls:
  - getRTPositionCMM()
returns:
  type: unknown
  text: The position of the rotary table in machine coordinates.
labels: [Documented]
manual: p. 1-113
---

## Notes

- You can't set this value. For the relative position that features in the plan use, see [`getRTPosition`](/docs/reference/functions/getRTPosition.md).
- **Not verified:** The type of the result, and its unit.
