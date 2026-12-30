---
name: defineFunctionStart
group: Measurement Functions
task: Define your own functions
description: Starts a function of your own, which you run later by its name.
calls:
  - defineFunctionStart(functionName)
arguments:
  - name: functionName
    type: String
    text: The name you give the function.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-85–1-87
---

## Notes

- The lines between `defineFunctionStart` and [`defineFunctionEnd`](/docs/reference/functions/defineFunctionEnd.md) are your function. [`executeFunctionNamed`](/docs/reference/functions/executeFunctionNamed.md) runs it.
- `executeFunctionNamed` takes only the name of the function. To give the function a value, set a [parameter](/docs/reference/parameters.md) before the call and read it inside the function.
- **Documented:** The manual's example (pp. 1-86–1-87) defines `SUM` with the line `C=A+B` and ends it with `defineFunctionEnd("C")`. With `A=13` and `B=5`, `executeFunctionNamed("SUM")` gives `18`.
- **Observed in CALYPSO:** A function shares its parameters with the script that calls it. It read a value set before the call, and a value set inside it was still there afterwards. Pick names inside the function that your script doesn't use.
- **Observed in CALYPSO:** A second definition with the same name replaced the first.
- **Observed in CALYPSO:** Without a `defineFunctionEnd`, the lines after `defineFunctionStart` did not run, and no warning appeared. This went on in the next script in the same measurement plan, until its `defineFunctionEnd` line.
- **Documented:** The manual also passes the name of such a function to [`generateTableColumn`](/docs/reference/functions/generateTableColumn.md) (p. 1-55).
