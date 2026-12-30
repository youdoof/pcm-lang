---
name: isParameterDefined
group: Measurement Functions
task: Work with parameters
description: Tells you whether a parameter, or one item of a List, has a value.
calls:
  - isParameterDefined(parameterName, [loopIndex])
arguments:
  - name: parameterName
    type: String
    text: The name of the parameter, in quotes.
  - name: loopIndex
    type: Number
    text: Which item of a List to check. You can leave it out.
returns:
  type: Boolean
  text: "`true` if the parameter, or that item, is defined. Otherwise `false`."
labels: [Documented, Known from use]
manual: p. 1-98
---

## Example

```pcm
foo = 8
display(isParameterDefined("foo"))  // true
display(isParameterDefined("bar"))  // false, if bar was never set
```

## Notes

- Check before you read a value from somewhere else, so that you don't get the warning for a parameter without a value.
- **Known from use:** For a *List*, give the index, as in `isParameterDefined("foo", 1)`. If `foo` is a *List*, `isParameterDefined(foo)` gives `9999`.
- **Observed in CALYPSO:** After `u1c$d = 3`, `isParameterDefined("u1c$d")` gave `true`. After `u1a.b = 3`, `isParameterDefined("u1a.b")` gave `false`. So a line that looks like it sets a parameter may not do it. Keep dots out of the names you choose.
- **Not verified:** Whether the name of a *List* in quotes, without the index, gives `9999` too.
- **Not verified:** What you get without the quotes if the value is a *String*. CALYPSO may use the value of the parameter as the name to look for.
