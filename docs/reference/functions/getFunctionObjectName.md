---
name: getFunctionObjectName
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Gives you the name of the current characteristic.
calls:
  - getFunctionObjectName()
returns:
  type: String
  text: The name of the current characteristic.
labels: [Documented]
manual: p. 1-94
---

## Notes

- Use it in a function that you define with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md), to get at the characteristic that the function is working on.
- **Documented:** The manual's example of such a function is `badElementFormula`, which sets the criterion for measuring a part again (p. 1-94).
