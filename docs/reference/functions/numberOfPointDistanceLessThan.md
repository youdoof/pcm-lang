---
name: numberOfPointDistanceLessThan
group: Measurement Functions
task: Read curve points
description: Counts the curve points whose deviation is smaller than a reference value.
calls:
  - numberOfPointDistanceLessThan(curveFormName, referenceValue)
arguments:
  - name: curveFormName
    type: String
    text: The name of the curve form.
  - name: referenceValue
    type: Number
    text: The value that each deviation is compared with.
returns:
  type: Number
  text: The number of points.
labels: [Documented]
manual: p. 1-100
---

## Notes

- For the points with a greater deviation, use [`numberOfPointDistanceExceed`](/docs/reference/functions/numberOfPointDistanceExceed.md).
- **Not verified:** Whether a negative deviation is compared with its sign or by its size alone.
