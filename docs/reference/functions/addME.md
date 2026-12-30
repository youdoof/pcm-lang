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
- **Not verified:** Where in a measurement plan the call has to stand to take effect.
