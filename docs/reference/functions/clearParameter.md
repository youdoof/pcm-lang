---
name: clearParameter
group: Measurement Functions
task: Work with parameters
description: Deletes the parameters you name, or all that are not set in the Parameter window of the plan.
calls:
  - clearParameter([parameterName], ...)
arguments:
  - name: parameterName
    type: String
    text: The name of a parameter to delete, in quotes. Add as many as you need. Leave it out to delete all but the parameters in the plan's Parameter window.
labels: [Documented, Known from use]
manual: p. 1-84
---

## Example

```pcm
foo = 8
bar = 9
clearParameter("foo")
display(isParameterDefined("foo"))  // false
display(isParameterDefined("bar"))  // true
```

## Common mistake

```pcm
foo = "bar"
bar = 9

// Wrong: deletes bar, not foo
clearParameter(foo)

// Right: deletes foo
clearParameter("foo")
```

**Known from use:** Without quotes, CALYPSO takes the value of `foo` as the name.

## Notes

- Without a name, it clears every parameter except those set under **Plan > Advanced > Parameter**.
- A script that reads a deleted parameter gets the same warning as for one that was never set.
- Clear parameters that must not carry an old value. Values left over from another plan or file can cause trouble.
- **Not verified:** Whether a measurement plan that is set to behave like an older version of CALYPSO also loses the parameters from the Parameter window.
