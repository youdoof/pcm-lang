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
- Put `defineFunctionEnd` outside every block, below the `endif` of an `if`. Inside an `if`, it does not end the function, so the lines below it don't run.
- Put the quotes around the parameter's name. The manual's example does (p. 1-87).
- **Observed in CALYPSO:** With `defineFunctionEnd(0)` inside an `if`, the lines after `endif` did not run, and no warning appeared.
- **Observed in CALYPSO:** A function that ended with `defineFunctionEnd(v147)`, without quotes, returned the right value, and CALYPSO warned `Parameter: v147 is not defined.`
- **Not verified:** Whether the missing quotes are what caused that warning.
