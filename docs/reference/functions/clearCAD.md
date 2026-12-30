---
name: clearCAD
group: CAD
task: Load and show the model
description: Empties the CAD window.
calls:
  - clearCAD()
labels: [Documented]
manual: p. 1-84
---

## Example

```pcm
clearCAD()  // the CAD window is now empty
```

## Notes

- **Known from use:** `clearCAD` removes every CAD model.
- **Known from use:** In simulation, it also removes the stylus system and the machine from the window.
- To load a model again, see [`loadCADFile`](/docs/reference/functions/loadCADFile.md).
- **Not verified:** Whether the model is still there when you open the measurement plan again. Try it on a copy of the plan first.
