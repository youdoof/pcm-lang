---
name: addME
group: Measurement Functions
task: Choose what runs, or stop
description: Adds features to the scope of measurement.
calls:
  - addME(featureName, ...)
arguments:
  - name: featureName
    type: String
    text: The name of a feature. Add as many as you need, with commas between them.
labels: [Documented]
manual: p. 1-83
---

## Notes

- This only works if **Order of run** is set to **From Feature List**.
- To add characteristics, use [`addCF`](/docs/reference/functions/addCF.md).
- **Documented:** The manual has `addME` in an example for the [pre settings of the measurement plan](/docs/reference/where-code-goes.md#pre-settings-and-post-settings), but only in a comment (p. 1-55).
- **Not verified:** Where the call has to stand to take effect.
