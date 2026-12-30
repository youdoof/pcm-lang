---
name: rtPositionOffset
group: CMM Access
task: Rotary table
description: Sets an offset angle for the rotary table, which is saved in the measurement plan.
calls:
  - rtPositionOffset(angle)
arguments:
  - name: angle
    type: Number
    text: The offset angle in radians. Write `rad(10)` for 10 degrees.
labels: [Documented]
manual: p. 1-117
---

## Notes

- **Documented:** The manual's example puts the call in the pre settings, to use the rotary table for positioning several equal workpieces. The angle can be a formula, such as one that uses a part index that is asked for at every start (pp. 1-56–1-57).
- **Documented:** If the plan has this call, home the rotary table before the CNC run (p. 1-57).
- **Documented:** The offset is saved in the measurement plan and stays even after you delete the call. Home the rotary table by hand when you change to another plan, or when you remove the call or add it again. That resets the value. You do not have to home it between the runs of a series (p. 1-57).
- **Documented:** The manual also says that the call moves the rotary table to the position (p. 1-117).
- **Not verified:** Whether the table moves at the moment of the call. The two places in the manual describe the call in different ways.
