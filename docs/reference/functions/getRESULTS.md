---
name: getRESULTS
group: File Handling
task: Find folders and files
description: Gives the folder for the results of the measurement plan.
calls:
  - getRESULTS()
returns:
  type: String
  text: The path of the folder where the results are stored.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-96
---

## Example

```pcm
foo = getRESULTS() + "\foo.txt"
addToFile(foo, "bar")  // foo.txt is now in the results folder
```

## Notes

- **Observed in CALYPSO:** `addToFile` worked with a path made from `getRESULTS()`, a `\` and a file name.
- **Known from use:** The path is a full path.
- To see which folder it is, add `display(getRESULTS())`.
- **Not verified:** Whether `getRESULTS()` and [`directoryPath("results")`](/docs/reference/functions/directoryPath.md) always give the same folder.
