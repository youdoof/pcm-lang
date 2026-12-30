---
name: measureMTMValue
group: CMM Access
task: Rotary table
description: Moves the rotary table to measure its mass moment of inertia, load included.
calls:
  - measureMTMValue()
labels: [Documented]
manual: p. 1-115
warning: This moves the rotary table. Make sure the stylus is clear first. Run at a low speed, and keep a hand on the speed knob.
---

## Notes

- The function needs a suitable rotary table that is installed and logged in.
- Use it to choose for yourself when the measurement happens.
- **Documented:** `getRTData("mtmValue")` gives the current value in kg·m² (p. 1-112). See [`getRTData`](/docs/reference/functions/getRTData.md).
- **Documented:** If you know the value already, [`setMTMValue`](/docs/reference/functions/setMTMValue.md) gives it to CALYPSO (p. 1-118).
