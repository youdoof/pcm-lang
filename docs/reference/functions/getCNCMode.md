---
name: getCNCMode
group: CMM Access
task: Run state
description: "Tells you how the CMM travels: manually or under CNC control."
calls:
  - getCNCMode()
returns:
  type: String
  text: "`\"manual\"` or `\"cnc\"`."
labels: [Documented, Known from use]
manual: p. 1-110
---

## Example

```pcm
foo = getCNCMode()
display(foo)  // manual or cnc
```
