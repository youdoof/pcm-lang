---
name: getCFAttribute
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Gives you the current value of an attribute of a characteristic.
calls:
  - getCFAttribute([characteristicName], attributeName)
arguments:
  - name: characteristicName
    type: String
    text: The name of the characteristic. Leave it out only inside a function, where you then get the current characteristic.
  - name: attributeName
    type: String
    text: The name of the attribute to read.
returns:
  type: unknown
  text: The current value of the attribute.
labels: [Documented]
manual: p. 1-93
---

## Notes

- Without `characteristicName`, the call works only inside a function that you define with [`defineFunctionStart`](/docs/reference/functions/defineFunctionStart.md).
- **Documented:** A function that [`generateTableColumn`](/docs/reference/functions/generateTableColumn.md) calls can use this to read attributes of the current characteristic (p. 1-73).
- **Documented:** The manual's Q-DAS example reads the attribute `"u_k0053operation"` in such a function (p. 1-55).
- To set an attribute of the current characteristic, use [`setCFAttribute`](/docs/reference/functions/setCFAttribute.md).
