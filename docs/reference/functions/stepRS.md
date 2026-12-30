---
name: stepRS
group: CMM Access
task: Position and movement
description: Moves the machine by a distance along each axis of an alignment, starting where the probe is now.
calls:
  - stepRS(x, y, z)
  - stepRS(x, y, z, alignment)
arguments:
  - name: x
    type: Number
    text: How far to move along the X axis of the alignment.
  - name: y
    type: Number
    text: How far to move along the Y axis of the alignment.
  - name: z
    type: Number
    text: How far to move along the Z axis of the alignment.
  - name: alignment
    type: unknown
    text: The alignment whose axes to move along. If you leave it out, it is the base alignment.
labels: [Documented]
manual: p. 1-119
warning: This moves the machine. Check that the path is clear. Run at a low speed, and keep a hand on the speed knob.
---

## Notes

- To move to a position instead of by a distance, use [`positionRS`](/docs/reference/functions/positionRS.md).
- **Not verified:** How to write the alignment, such as a name in quotes. The manual shows no example.
- **Not verified:** Which unit `x`, `y` and `z` are in. The manual does not say.
