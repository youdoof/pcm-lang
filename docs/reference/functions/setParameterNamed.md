---
name: setParameterNamed
group: Measurement Functions
task: Work with parameters
description: Gives a value to a parameter whose name is in a String.
calls:
  - setParameterNamed(parameterName, value, [loopIndex])
arguments:
  - name: parameterName
    type: String
    text: The name of the parameter, in quotes, or a parameter that holds the name.
  - name: value
    type: Any
    text: The value to store.
  - name: loopIndex
    type: Number
    text: Which item of a List to set. You can leave it out.
labels: [Documented, Known from use]
manual: p. 1-107
---

## Example

```pcm
for bar = 1 to 3
    setParameterNamed("foo" + text(bar), bar * 10)
next bar
display(compute("foo2"))  // 20
```

## Common mistake

```pcm
foo = "bar"

// Wrong: sets bar, not foo
setParameterNamed(foo, 5)

// Right
setParameterNamed("foo", 5)
```

Without quotes, CALYPSO takes the value of `foo` as the name.

## Notes

- **Known from use:** If the parameter does not exist yet, this creates it. With a `loopIndex`, it becomes a *List*.
- **Known from use:** A *Number* that you put into a *List* this way is stored as a *String*. Use [`val`](/docs/reference/functions/val.md) if you need a *Number*.
- **Known from use:** Places that you skip in a *List* hold `nil`.
