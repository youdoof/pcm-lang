---
name: outputMultiQdas
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Creates a separate Q-DAS evaluation according to a characteristic attribute you name.
calls:
  - outputMultiQdas(attributeName)
arguments:
  - name: attributeName
    type: String
    text: The name of the characteristic attribute.
labels: [Documented]
manual: p. 1-100
---

## Notes

- **Documented:** The manual's Q-DAS example calls `outputMultiQdas("u_k0053operation")`, and its comment says this sets the column that splits the files (p. 1-55). The page also says that the function adds columns to the table file.
- **Documented:** A comment in that example says to put the script in the pre settings of the measurement plan, or in the file `inspection_start_pcm.txt` in the plan's folder (p. 1-55). See [files that run by themselves](/docs/reference/where-code-goes.md#files-that-run-by-themselves).
