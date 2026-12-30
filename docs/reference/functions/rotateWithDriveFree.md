---
name: rotateWithDriveFree
group: Undocumented functions
task: Rotary table
description: Turns the rotary table. You give the angle in radians.
calls:
  - rotateWithDriveFree(angle)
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
// rotateWithDriveFree(rad(90))
```

## Notes

- **Not verified:** Whether the angle is a position to turn to or an amount to turn by.
- **Not verified:** Whether the stylus is moved clear before the table turns. Don't count on it.
