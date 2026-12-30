---
name: lowerableRT
group: CMM Access
task: Rotary table
description: Raises or lowers a lowerable rotary table, or tells you whether it is up or down.
calls:
  - lowerableRT(action)
arguments:
  - name: action
    type: String
    text: "`\"UP\"` lifts the table, `\"DOWN\"` lowers it, and `\"STATUS\"` asks where it is."
returns:
  type: String
  text: With `"STATUS"`, you get `"UP"` or `"DOWN"`. Without a lowerable rotary table you get `9999`.
labels: [Documented]
manual: pp. 1-114–1-115
warning: This moves the rotary table. Make sure the stylus is clear first. Run at a low speed, and keep a hand on the speed knob.
---

## Notes

- **Documented:** To find out whether your rotary table can be lowered at all, use `getRTData("lowerableRT")`, which gives `true` if it can (p. 1-112). See [`getRTData`](/docs/reference/functions/getRTData.md).
