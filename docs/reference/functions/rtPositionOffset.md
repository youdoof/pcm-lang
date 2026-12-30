---
name: rtPositionOffset
group: CMM Access
task: Rotary table
description: "Sets an offset angle for the rotary table, kept with the measurement plan."
calls:
  - rtPositionOffset(angle)
arguments:
  - name: angle
labels: [Documented]
manual: p. 1-117
old_notes: "`angle` is in radians. The manual describes the call in two ways: here it “moves” the rotary table to a position, but its example (pp. 1-56–1-57) puts the call in the presettings and says that the offset angle is saved in the measurement plan, even after the function is deleted. This page follows the example. The rotary table must be homed before the CNC run (p. 1-57)."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-117)"
---
