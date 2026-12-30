---
name: directoryPath
group: File Handling
task: Find folders and files
description: Gives the path of a CALYPSO folder that you name.
calls:
  - directoryPath(name)
arguments:
  - name: name
    type: String
    text: The name of the folder, in quotes, such as `"results"`. The table below lists the names.
returns:
  type: String
  text: The path of that folder.
labels: [Documented, Known from use]
manual: pp. 1-71–1-72
---

## Example

```pcm
foo = directoryPath("results")
display(foo)  // the path of the results folder
```

## Notes

- **Documented:** The names you can pass are these (2021 manual, p. 1-72):

  | Name | Folder |
  | --- | --- |
  | `actuals` | Actual values |
  | `actualInspection` | The current measurement plan |
  | `applicationData` | The user directory, for example the `Zeiss\CALYPSO` folder under `C:\Users\Public\Documents` |
  | `defaultInspections` | The default folder for measurement plans, `\workarea\inspections` |
  | `defaultResults` | The default folder for results, `\workarea\results` |
  | `formplott` | CALYPSO form plots |
  | `inspections` | Measurement plans, as set by the user |
  | `programFiles` | Program data, in the CALYPSO installation folder |
  | `protform` | Printout templates |
  | `results` | Results, as set by the user |
  | `workarea` | The workarea |

- **Documented:** The manual describes `"actualInspection"` with the same words as [`getActualInspectionDir`](/docs/reference/functions/getActualInspectionDir.md): the folder of the current measurement plan (pp. 1-72–1-73).
- **Known from use:** Most of these paths need a `\` before a file name that you add to them. Show the path with `display` first, to see whether it already ends in one.
- **Not verified:** Whether `directoryPath("results")` and [`getRESULTS`](/docs/reference/functions/getRESULTS.md) always give the same folder.
