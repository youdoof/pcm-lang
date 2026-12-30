---
name: redrawCAD
group: Input / Output
task: Show something
description: Computes all features again and updates the CAD window.
calls:
  - redrawCAD()
labels: [Documented]
manual: p. 1-70
---

## Example

```pcm
// The features are computed again and the CAD window is updated.
redrawCAD()
```

## Notes

- It computes all the features again, not only the picture, so expect it to take longer on a large plan.
