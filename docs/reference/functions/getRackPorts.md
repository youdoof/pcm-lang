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
foo.removeFirst  // takes off the first item, here the empty entry
display(foo)
```

## Notes

- `.values` gives you the stylus systems without the rack places.
- Keep `foo.removeFirst` on a line of its own, as in the example.
- [`removeFirst`](/docs/reference/attributes.md#lists) takes off the first item, whatever it is.
- **Not verified:** What the first item is if no rack place is empty. You might lose a stylus system from your list.
