---
name: displayPositionCMM
group: CMM Access
task: Position and movement
description: Opens the Position window and gives you the coordinates it showed last.
calls:
  - displayPositionCMM()
returns:
  type: unknown
  text: The most recently displayed coordinates, after the operator clicks OK.
labels: [Documented, Known from use]
manual: pp. 1-109–1-110
---

## Example

```pcm
foo = displayPositionCMM()
display(foo)  // the position the window showed last
```

## Notes

- The window shows where the probe is in the machine coordinate system, like a dial gage.
- The operator can set one coordinate or all of them to `0` in the window. After that, the window shows how far the probe is from the place where it was zeroed. You get what the window showed, so a zeroed coordinate is no longer a machine coordinate.
- **Not verified:** What you get if the operator closes the window without clicking OK.
