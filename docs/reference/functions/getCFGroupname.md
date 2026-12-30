---
name: getCFGroupname
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Gives you the name of the highest-level group that a characteristic belongs to.
calls:
  - getCFGroupname([characteristicName])
arguments:
  - name: characteristicName
    type: String
    text: The name of the characteristic. Leave it out only inside a function.
returns:
  type: String
  text: The name of the highest-level group.
labels: [Documented]
manual: p. 1-93
---

## Notes

- Without `characteristicName`, the call works only inside a function that you define with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md).
- For the lowest-level group, use [`getCFGroupname2`](/docs/reference/functions/getCFGroupname2.md).
