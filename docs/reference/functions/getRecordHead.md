---
name: getRecordHead
group: Protocol Access
task: Report header
description: Gives you what a variable in the report header holds.
calls:
  - getRecordHead(variable)
arguments:
  - name: variable
    type: String
    text: The name of the header variable, in quotes.
returns:
  type: String
  text: The present value of the header variable.
labels: [Documented]
manual: p. 1-123
---

## Example

```pcm
foo = getRecordHead("order")
display(foo)  // what the header variable order holds
```

## Notes

- **Documented:** The manual uses the header variables `"order"` and `"planid"`, the name of the measurement plan (2021 manual, pp. 1-27 and 1-85). For the full list, it sends you to "Printout header data" in the operating instructions for the base module (p. 1-125).
- **Documented:** If you put the value into a file name, use [`getRecHdForFil`](/docs/reference/functions/getRecHdForFil.md) instead. A date such as `3/15/07` would otherwise create folders that you did not want. `getRecHdForFil` gives `3_15_07` (p. 1-123).
- **Not verified:** What you get if the variable is empty or the name is wrong.
