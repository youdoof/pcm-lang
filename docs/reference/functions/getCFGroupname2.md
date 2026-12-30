---
name: getCFGroupname2
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Gives you the name of the lowest-level group that a characteristic belongs to.
calls:
  - getCFGroupname2([characteristicName])
arguments:
  - name: characteristicName
    type: String
    text: The name of the characteristic. Leave it out only inside a function.
returns:
  type: String
  text: The name of the lowest-level group.
labels: [Documented]
manual: p. 1-93
---

## Notes

- Without `characteristicName`, the call works only inside a function that you define with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md).
- For the highest-level group, use [`getCFGroupname`](/docs/reference/functions/getCFGroupname.md).
