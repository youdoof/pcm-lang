---
name: getNextStylusSystemName
group: CMM Access
task: Styli and probes
description: Gives you the name of the next stylus system that a stylus system change needs.
calls:
  - getNextStylusSystemName()
returns:
  type: unknown
  text: The name of the next stylus system required.
labels: [Documented]
manual: p. 1-110
---

## Example

```pcm
foo = getNextStylusSystemName()
display(foo)  // the next stylus system required
```

## Notes

- **Not verified:** What you get if no stylus system change is coming.
