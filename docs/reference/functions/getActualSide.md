---
name: getActualSide
group: CMM Access
task: Position and movement
description: Gives you the current clearance plane.
calls:
  - getActualSide()
returns:
  type: String
  text: The current clearance plane, such as `+Z`.
labels: [Documented, Known from use]
manual: p. 1-110
---

## Example

```pcm
foo = getActualSide()
display(foo)  // such as +Z
```

## Notes

- **Known from use:** The result is one of `+X`, `-X`, `+Y`, `-Y`, `+Z` and `-Z`.
- **Not verified:** What you get if there is no current clearance plane.
