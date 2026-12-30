---
name: getPositionCMM
group: CMM Access
task: Position and movement
description: Gives you the position of the probe in machine coordinates.
calls:
  - getPositionCMM()
returns:
  type: unknown
  text: The current position of the probe in machine coordinates.
labels: [Documented, Known from use]
manual: p. 1-110
---

## Example

```pcm
foo = getPositionCMM()
display(foo.x)  // the X value of the position
```

## Notes

- **Known from use:** The result has `.x`, `.y` and `.z`.
- **Not verified:** Which point of the probe the coordinates stand for, such as the stylus tip.
- **Not verified:** Whether the values are in inches in a measurement plan that uses inches.
