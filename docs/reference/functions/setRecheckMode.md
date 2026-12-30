---
name: setRecheckMode
group: Measurement Functions
task: Measure a part again
description: Turns repeat measurements on or off for the measurement plan. A 1 as the second value can delete a results folder.
calls:
  - setRecheckMode(recheck, [reset], [maximum])
arguments:
  - name: recheck
    type: Number
    text: "`1` turns repeat measurements on, and `0` turns them off."
  - name: reset
    type: Number
    text: "`1` resets all part numbers, and `0` does not. Do not use `1`, because it can delete a results folder."
  - name: maximum
    type: Number
    text: The largest number of repeat measurements. `0` means no limit.
labels: [Documented]
manual: pp. 1-107–1-108
warning: Do not use 1 as the second value. It can delete a results folder.
---

## Notes

- To set a maximum, give `0` as the second value, so that no part numbers are reset. The manual does not show how to leave the second value out and still give a maximum.
- **Documented:** [`getRecheckMode`](/docs/reference/functions/getRecheckMode.md) tells you whether repeat measurements are on: `1` for on, `0` for off (p. 1-96).
