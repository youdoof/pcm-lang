---
name: rotateReference
group: Undocumented functions
task: Rotary table
description: Moves the rotary table like a homing run and resets its offset.
calls:
  - rotateReference()
labels: [Known from use]
warning: This moves the rotary table. Make sure the stylus is clear first. Run at a low speed, and keep a hand on the speed knob.
---

## Example

```pcm
// The next line homes the rotary table and resets its offset.
// Uncomment the line below only if you know what you are doing.
// rotateReference()
```

## Notes

- It works like homing the rotary table.
- It resets the rotary table offset.
- **Documented:** [`getRTOffset`](/docs/reference/functions/getRTOffset.md) returns the rotary table offset (2021 manual, p. 1-113).
