---
name: setCoordSysVisible
group: Undocumented functions
task: CAD window
description: Shows or hides the coordinate system in the CAD window.
calls:
  - setCoordSysVisible(visible)
arguments:
  - name: visible
    type: Boolean
    text: "`true` shows the coordinate system, `false` hides it."
labels: [Known from use]
---

## Example

```pcm
setCoordSysVisible(false)  // hides the coordinate system
setCoordSysVisible(true)   // shows it again
```
