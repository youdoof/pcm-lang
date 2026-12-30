---
name: getRackPorts
group: Undocumented functions
task: Styli
description: Gives you each place of the stylus rack with the stylus system in it.
calls:
  - getRackPorts()
returns:
  type: unknown
  text: The rack places as keys, each with its stylus system as the value. An empty place has `""`.
labels: [Known from use]
---

## Example

<!-- docscheck-expect: 3: advisory [external-parameter-read] -->

```pcm
// the stylus systems of all rack places, sorted
foo = getRackPorts().values.asSet.asList.sort
display(foo)
```

## Notes

- `.values` gives you the stylus systems without the rack places.
- An empty place adds a `""` to the *List*.
- **Not verified:** Whether that `""` is always the first item, and whether [`.removeFirst`](/docs/reference/attributes.md#lists) takes it off `foo` itself.
