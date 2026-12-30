---
name: compute
group: Measurement Functions
task: Work with parameters
description: Works out an expression, or a parameter name, that you give as a String.
calls:
  - compute(expression)
arguments:
  - name: expression
    type: String
    text: The expression or the parameter name, as a String.
returns:
  type: Any
  text: The value of the expression or of the parameter.
labels: [Documented, Known from use]
manual: p. 1-85
---

## Example

```pcm
foo_bar = 4711
baz = "foo_" + "bar"
display(compute(baz))  // 4711
display(compute("2 + 3"))  // 5
```

## Notes

- Use `compute` when you build the name or the expression while the script runs.
- To read a parameter by name, you can also use [`getParameterNamed`](/docs/reference/functions/getParameterNamed.md).
- **Not verified:** What `compute` does with more than one *String*. The manual shows one.
