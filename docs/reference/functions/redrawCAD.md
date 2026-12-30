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
redrawCAD()  // the CAD window is updated
```

## Notes

- It does more than draw the picture again. The more features the plan has, the more there is to compute.
