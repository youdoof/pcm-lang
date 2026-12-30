---
name: numberOfPointDistanceExceed
group: Measurement Functions
task: Read curve points
description: Counts the curve points whose deviation is greater than a reference value.
calls:
  - numberOfPointDistanceExceed(curveFormName, referenceValue)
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

- For the points with a smaller deviation, use [`numberOfPointDistanceLessThan`](/docs/reference/functions/numberOfPointDistanceLessThan.md).
- **Documented:** The manual's example passes `0.025` for `"CurveForm1"`, but its explanation says that it counts deviations greater than 0.0025 (p. 1-100).
- **Not verified:** Whether a negative deviation is compared with its sign or by its size alone.
