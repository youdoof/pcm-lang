---
name: getParameterNamed
group: Measurement Functions
task: Work with parameters
description: Reads a parameter whose name is in a String, or one item of a List.
calls:
  - getParameterNamed(parameterName, [index])
arguments:
  - name: parameterName
    type: String or List
    text: The name of the parameter, as a String. To read an item of a List, you can also give the List itself.
  - name: index
    type: Number
    text: Which item of the List to read, counted from 1. You can leave it out.
returns:
  type: Any
  text: The value of the parameter, or the item of the List.
labels: [Documented, Known from use]
manual: pp. 1-95–1-96
---

## Example

```pcm
foo1 = 10
bar = 1
baz = getParameterNamed("foo" + text(bar))
display(baz)  // 10, the value of foo1
```

## Common mistake

```pcm
foo = "bar"

// Wrong: looks for a parameter named bar
display(getParameterNamed(foo))  // 9999

// Right
display(getParameterNamed("foo"))  // bar
```

**Known from use:** Without quotes, CALYPSO takes the value of `foo` as the name. Here nothing is named `bar`, so you get `9999`. Leave the quotes out only when the value is the name you want, as in the manual's example below.

## Notes

- **Known from use:** A *List* works with or without quotes: `getParameterNamed(foo, 1)` or `getParameterNamed("foo", 1)`.
- **Documented:** The manual (p. 1-96) builds the name in a parameter and passes it without quotes: `ParameterName = "diameter" + text(i)`, then `getParameterNamed(ParameterName)`.
- **Documented:** The manual (p. 1-119) reads an item of a *List* from [`readListFile`](/docs/reference/functions/readListFile.md) with `getParameterNamed(ALIST,1)`.
