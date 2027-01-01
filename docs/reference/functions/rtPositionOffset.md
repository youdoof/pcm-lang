---
name: rtPositionOffset
group: CMM Access
task: Rotary table
description: Moves the rotary table to the position you give as an offset angle, which is saved in the measurement plan.
calls:
  - rtPositionOffset(angle)
arguments:
  - name: angle
    type: Number
    text: The offset angle in radians. Write `rad(10)` for 10 degrees.
labels: [Documented]
manual: p. 1-117
warning: This moves the rotary table. Make sure the stylus is clear first. Run at a low speed, and keep a hand on the speed knob.
---

## Notes

- **Documented:** This call moves the rotary table to the position you give (p. 1-117).
- **Documented:** If the plan has this call, home the rotary table before the CNC run (p. 1-57).
- **Documented:** The offset angle stays in the measurement plan even after you delete the call. Home the rotary table by hand each time you change to another plan, remove the call or add it again. That resets the value (p. 1-57).
- **Documented:** You don't have to home the rotary table between the runs of a series (p. 1-57).
- **Documented:** The manual's example measures several equal workpieces on the rotary table, with the call in the [pre settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings). The angle can be a formula, such as one with a part index that the operator enters at every start. You can also set it in AutoRun (pp. 1-56–1-57).
- **Not verified:** When the table moves: at the call itself, or later in the run. The manual says in one place that the call moves the table, and in the other describes only an offset angle that is saved.
