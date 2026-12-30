---
name: loadCADFile
group: CAD
task: Load and show the model
description: Loads a CAD file of type SAB or SAT.
calls:
  - loadCADFile(path)
arguments:
  - name: path
    type: String
    text: The complete path of the `.sab` or `.sat` file.
labels: [Documented]
manual: p. 1-98
---

## Notes

- **Documented:** The manual’s example builds the path from the plan’s folder: `getActualInspectionDir()+"\model.sab"`, with [`getActualInspectionDir`](/docs/reference/functions/getActualInspectionDir.md).
