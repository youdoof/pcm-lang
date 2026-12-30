---
name: exportCharacteristicsHierarchy
group: File Handling
task: Export results and points
description: Writes all characteristics of the measurement plan to a text file, indented by group.
calls:
  - exportCharacteristicsHierarchy()
labels: [Documented, Known from use]
manual: p. 1-72
---

## Example

```pcm
exportCharacteristicsHierarchy()
foo = getActualInspectionDir() + "\cfHierarchy.txt"
display(fileExists(foo))  // true: the file is in the plan's folder
```

## Notes

- **Documented:** The file is called `cfHierarchy.txt` and goes to the folder of the current measurement plan. You can't choose another name or place (2021 manual, p. 1-72).
- **Documented:** There is one characteristic on each line, with one blank before the name for each level of groups. You can use the file to make selection lists, for example for FACS (p. 1-72).
- **Known from use:** The characteristics are in the order of the Characteristics window.
- **Documented:** To write the list before each save of the measurement plan, put the call in a file named `inspection_pre_save_pcm.txt` (pp. 1-28, 1-72). See [Files that run by themselves](/docs/reference/where-code-goes.md#files-that-run-by-themselves).
- **Not verified:** Whether it replaces a `cfHierarchy.txt` that is already there or adds to it.
