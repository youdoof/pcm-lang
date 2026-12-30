---
name: inspectionToleranceState
group: Measurement Functions
task: Read results and nominal values
description: Counts the characteristics or alignments with a given status, or gives you the tolerance status of the whole measurement plan.
calls:
  - inspectionToleranceState([toleranceStatus])
arguments:
  - name: toleranceStatus
    type: String
    text: One of the words in the notes below, in quotes. Leave it out to get the status of the whole plan.
returns:
  type: Any
  text: With a word, the number of characteristics or alignments. Without one, the status of the plan, such as `#inTolerance`.
labels: [Documented, Known from use]
manual: pp. 1-97–1-98
---

## Example

```pcm
// In the post settings of the measurement plan
foo = inspectionToleranceState("outOfTolerance")
display(foo)  // how many characteristics are out of tolerance
```

## Notes

- The words you can pass, and what each one counts:
  - `total`: all characteristics
  - `inTolerance`: characteristics within tolerance
  - `outOfLimit`: characteristics over the warning limit
  - `outOfTolerance`: characteristics out of tolerance
  - `noResult`: characteristics that are not calculated
  - `wpSystem`: alignments
  - `wpSystemNoResult`: alignments that are not calculated
- Without a word, you get one of these statuses:
  - `#notDefined`: there is no status yet
  - `#inTolerance`: every feature is within its tolerances
  - `#outOfLimit`: at least one feature is outside the warning limits
  - `#outOfTolerance`: at least one feature is outside its tolerances
- The manual suggests calling it in the post settings of the measurement plan.
- **Documented:** The manual's first sentence says that it counts features. Its table says characteristics and alignments (2021 manual, pp. 1-97–1-98).
- **Not verified:** Whether a count comes back as a *Number*, as the manual says, or as a *String*.
- **Not verified:** How to compare the status with a *String* in an `if`.
