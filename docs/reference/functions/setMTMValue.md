---
name: setMTMValue
group: CMM Access
task: Rotary table
description: Sets the mass moment of inertia that CALYPSO uses for the loaded rotary table.
calls:
  - setMTMValue(inertia)
arguments:
  - name: inertia
    type: Number
    text: The mass moment of inertia of the rotary table with its load, in kg·m².
labels: [Documented]
manual: p. 1-118
---

## Notes

- **Documented:** To read the current value, use [`getRTData("mtmValue")`](/docs/reference/functions/getRTData.md) (p. 1-112).
- **Documented:** [`measureMTMValue`](/docs/reference/functions/measureMTMValue.md) measures the value instead (p. 1-115).
