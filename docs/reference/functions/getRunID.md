---
name: getRunID
group: Measurement Functions
task: Choose what runs, or stop
description: Gives you the name of the mini-plan selected for the CNC start.
calls:
  - getRunID()
returns:
  type: String
  text: The name of the mini-plan.
labels: [Documented]
manual: p. 1-96
---

## Notes

- [`setRunID`](/docs/reference/functions/setRunID.md) sets which mini-plans are selected.
- **Documented:** The manual uses `getRunID` as part of the special part number for [`defineRecheckPartNumber`](/docs/reference/functions/defineRecheckPartNumber.md) (p. 1-85).
- **Not verified:** What you get if no mini-plan is selected, or more than one.
