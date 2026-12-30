---
name: rotateAbsolute
group: Undocumented functions
task: Rotary table
description: Turns the rotary table to an angle.
calls:
  - rotateAbsolute(angle)
arguments:
  - name: angle
    type: Number
    text: The angle in radians. For an angle in degrees, use `rad`, as in `rad(90)`.
labels: [Known from use]
warning: This moves the rotary table. Make sure the stylus is clear first. Run at a low speed, and keep a hand on the speed knob.
---

## Example

```pcm
// The next line turns the rotary table. rad(90) is 90 degrees.
// Uncomment the line below only if you know what you are doing.
// rotateAbsolute(rad(90))
```

## Notes

- CALYPSO shows a message that tells you to check for clearance.
- **Not verified:** Which zero position the angle counts from.
