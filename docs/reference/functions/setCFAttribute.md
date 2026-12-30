---
name: setCFAttribute
group: Measurement Functions
task: "Characteristics: names and attributes"
description: Sets an attribute of the current characteristic to a value.
calls:
  - setCFAttribute(attributeName, value)
arguments:
  - name: attributeName
    type: String
    text: The name of the attribute. The manual calls it a keyword.
  - name: value
    type: unknown
    text: The value to set.
labels: [Documented]
manual: p. 1-101
---

## Notes

- The attributes show up as extra columns in the table file of the characteristics, the one whose name ends in `chr.txt`.
- **Documented:** The manual's example puts `setCFAttribute("u_resultX", ParamX)` in the post settings of a characteristic. The table file then gets a column `u_resultX` with the value of `ParamX` on that characteristic's line (p. 1-101).
- To read an attribute, use [`getCFAttribute`](/docs/reference/functions/getCFAttribute.md).
