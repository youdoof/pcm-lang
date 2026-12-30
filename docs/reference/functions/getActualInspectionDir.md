---
name: getActualInspectionDir
group: File Handling
task: Find folders and files
description: Gives the folder of the current measurement plan.
calls:
  - getActualInspectionDir()
returns:
  type: String
  text: The path of the folder where the current measurement plan is stored.
labels: [Documented, Known from use]
manual: p. 1-73
---

## Example

```pcm
foo = getActualInspectionDir() + "\foo.txt"
display(foo)  // the full path of foo.txt in the plan's folder
```

## Notes

- **Documented:** Put a `\` between the folder and the file name, as the manual does in its example for [`loadCADFile`](/docs/reference/functions/loadCADFile.md) (p. 1-98).
- **Known from use:** The path is a full path.
- Use it to say exactly which file you mean, instead of giving a bare file name.
