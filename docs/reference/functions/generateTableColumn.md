---
name: generateTableColumn
group: File Handling
task: Export results and points
description: Adds a column to the characteristics table file and fills it with what a function returns.
calls:
  - generateTableColumn(column, functionName)
arguments:
  - name: column
    type: String
    text: The ID of the new column.
  - name: functionName
    type: String
    text: The name of the function whose return value goes into the column.
labels: [Documented]
manual: p. 1-73
---

## Notes

- **Documented:** The characteristics table file is the one whose name ends in `chr.txt`.
- **Documented:** Inside your function, [`getCFAttribute`](/docs/reference/functions/getCFAttribute.md) reads the attributes of the current characteristic.
- **Documented:** The manual's example (p. 1-55) makes the function with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md) and [`defineFunctionEnd`](/docs/reference/functions/defineFunctionEnd.md), and writes both arguments in quotes. Its syntax line (p. 1-73) shows no quotes.
