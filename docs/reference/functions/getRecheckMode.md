---
name: getRecheckMode
group: Measurement Functions
task: Measure a part again
description: Tells you whether repeat measurements are on.
calls:
  - getRecheckMode()
returns:
  type: Number
  text: "`1` if repeat measurements are on, `0` if they are off."
labels: [Documented]
manual: p. 1-96
---

## Notes

- **Documented:** You turn repeat measurements on and off with [`setRecheckMode`](/docs/reference/functions/setRecheckMode.md) (p. 1-107). Read its warning before you use it.
