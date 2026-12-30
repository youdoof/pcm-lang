---
name: inquireParameterList
group: Input / Output
task: Ask the operator
description: Shows a list in which you can enter several parameters at once.
calls:
  - inquireParameterList(parameterName, comment, ...)
arguments:
  - name: parameterName
    type: String
    text: The name of a parameter, in quotes.
  - name: comment
    type: String
    text: The explanation shown beside it. Add a name and a comment for each further parameter.
repeats: 2
labels: [Documented, Known from use]
manual: p. 1-69
---

## Example

```pcm
foo = 1
bar = 2
inquireParameterList("foo", "First number", "bar", "Second number")
display(foo + bar)  // 3, if you changed nothing
```

## Notes

- **Known from use:** Put each name in quotes. If `foo` is `1` and you write `foo` without quotes, CALYPSO looks for a parameter named `1`, and you get `9999`.
- **Documented:** Put the line in the pre settings or post settings. To open the list there, highlight the line and choose **Calculate** from the context menu (2021 manual, pp. 1-23 and 1-69).
- **Documented:** The list has the columns **Parameter**, **Value** and **Comment**. During a measuring run you can change only the **Value** column (p. 1-24).
- **Known from use:** A long comment is cut off, so keep it short.
- **Not verified:** Whether the list also opens by itself when a run reaches the line.
