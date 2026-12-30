---
name: getRTPosition
group: CMM Access
task: Rotary table
description: "Last position of the rotary table, as a relative value."
calls:
  - getRTPosition()
labels: [Documented]
manual: p. 1-113
old_notes: "The manual relates the value to features in the measurement plan and says that it can be set, but gives no way to set it here. It differs from the machine position, `getRTPositionCMM`, by the offset that `getRTOffset` returns (p. 1-113)."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-113)"
---
