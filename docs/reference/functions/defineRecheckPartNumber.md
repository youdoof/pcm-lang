---
name: defineRecheckPartNumber
group: Measurement Functions
task: Measure a part again
description: Sets your own expression to identify each part for repeat measurements.
calls:
  - defineRecheckPartNumber(expression)
arguments:
  - name: expression
    type: String
    text: A PCM expression that gives the identifier. The manual's example keeps it in a *String* parameter and passes the parameter.
labels: [Documented]
manual: p. 1-85
---

## Notes

- If you don't call it, the incremental part number identifies the data of a part for repeat measurements.
- The manual's example builds the identifier from [`getRunID`](/docs/reference/functions/getRunID.md) and [`getRecordHead`](/docs/reference/functions/getRecordHead.md).
- **Documented:** The manual's example puts quotation marks inside a quoted *String* without doubling them (p. 1-85). Don't copy that line. See [a quotation mark in a String](/docs/reference/core-syntax.md#a-quotation-mark-in-a-string).
- **Not verified:** Whether an expression with doubled quotation marks works here.
