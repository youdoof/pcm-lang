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

<!-- docscheck-expect: 4: advisory [external-parameter-read] -->

```pcm
// the stylus systems of all rack places, sorted
foo = getRackPorts().values.asSet.asList.sort
foo.removeFirst  // takes off the first item
display(foo)
```

## Notes

- `.values` gives you the stylus systems without the rack places.
- [`.removeFirst`](/docs/reference/attributes.md#lists) takes off the first item. Keep it on a line of its own, as in the example.
- **Not verified:** Whether the first item is always the `""` of an empty place. If it is not, you lose a stylus system from your list.
