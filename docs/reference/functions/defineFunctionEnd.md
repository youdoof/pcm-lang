---
name: defineFunctionEnd
group: Measurement Functions
task: Define your own functions
description: Ends a function of your own and sets the value it returns.
calls:
  - defineFunctionEnd(resultName)
arguments:
  - name: resultName
    type: String
    text: The parameter that holds the result, by name, in quotes.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-85–1-87
---

## Notes

- A function starts with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md), and you run it with [`executeFunctionNamed`](/docs/reference/functions/executeFunctionNamed.md).
- Put the quotes around the parameter's name. The manual's example does, with `defineFunctionEnd("C")` (p. 1-87).
- **Observed in CALYPSO:** With `defineFunctionEnd(0)` inside an `if`, the function stayed open: the lines after `endif` did not run, and no warning appeared. Put the end below the `endif`.
- **Observed in CALYPSO:** Two functions ended with a name without quotes, such as `defineFunctionEnd(v147)`. Both returned the right value, but CALYPSO warned about each name, as in `Parameter: v147 is not defined.`
- **Not verified:** Whether the missing quotes caused those warnings. They name the parameter, but no line.
