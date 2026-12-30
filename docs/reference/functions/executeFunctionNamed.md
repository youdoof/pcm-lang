---
name: executeFunctionNamed
group: Measurement Functions
task: Define your own functions
description: Runs a function that your script defined earlier and gives you its value.
calls:
  - executeFunctionNamed(functionName)
arguments:
  - name: functionName
    type: String
    text: The name you gave the function in `defineFunctionStart`.
returns:
  type: Any
  text: The value of the parameter that `defineFunctionEnd` names.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-86–1-87
---

## Notes

- Define the function before you call it, with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md) and [`defineFunctionEnd`](/docs/reference/functions/defineFunctionEnd.md).
- The call takes only the name. To give the function a value, set a parameter before the call.
- **Observed in CALYPSO:** After a function was defined a second time, the call gave the new value.
- **Not verified:** What you get for a name that no function has.
