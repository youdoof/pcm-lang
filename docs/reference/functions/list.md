---
name: list
group: Input / Output
task: Make a list
description: Makes a List of the values you give it.
calls:
  - list(value, ...)
arguments:
  - name: value
    type: Any
    text: An item of the List. Add as many as you need, with commas between them.
returns:
  type: List
  text: The values, in the order you gave them.
labels: [Documented, Known from use]
manual: p. 1-70
---

## Example

```pcm
foo = list("bar", "baz")
display(foo.size)                   // 2
display(getParameterNamed(foo, 1))  // bar
```

## Notes

- **Known from use:** Items are counted from 1, so `getParameterNamed(foo, 1)` gives the first one. [`getParameterNamed`](/docs/reference/functions/getParameterNamed.md) reads an item by its number, and [the List attributes](/docs/reference/attributes.md#lists) such as `.first` and `.size` work too.
- **Documented:** The items can be feature names, as in `list("Plane1", "Plane2")`, numbers or variables (2021 manual, pp. 1-11, 1-60 and 1-70).
- **Documented:** The formulas of **Recall** and **Recall Feature points** need a *List* of features. You can't get at the features themselves through the *List* (p. 1-70).
