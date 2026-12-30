---
name: setRecordHead
group: Protocol Access
task: Report header
description: Puts a new value into a variable in the report header.
calls:
  - setRecordHead(variable, value)
arguments:
  - name: variable
    type: String
    text: The name of the header variable, in quotes.
  - name: value
    type: String
    text: The new value.
labels: [Documented]
manual: p. 1-125
---

## Example

```pcm
setRecordHead("order", "foo")
display(getRecordHead("order"))  // foo
```

## Notes

- **Documented:** For the full list of header variables, the manual sends you to "Printout header data" in the operating instructions for the base module.
- To have the operator type the value, see [Ask for a value and check it](/site/content/guides/ask-for-a-value.md).
- **Not verified:** What happens if the name is wrong, or if the value is a *Number*.
