---
name: selectFileDialog
group: File Handling
task: Find folders and files
description: Lets the operator choose a file in a dialog and gives you its path or name.
calls:
  - selectFileDialog([directory], [filter], [title], [returnMode])
arguments:
  - name: directory
    type: String
    text: The folder the dialog shows, as a path or a name such as `"results"`. If blank, the folder of the measurement plan.
  - name: filter
    type: String
    text: Which files the dialog offers, such as `"*.pdf"`. You can leave it out.
  - name: title
    type: String
    text: The text in the title bar of the dialog. You can leave it out.
  - name: returnMode
    type: Number
    text: What you get back. `0` or blank is the full path, `1` the file name, `2` the folder and `3` a file object.
returns:
  type: Any
  text: The path, file name or folder of the chosen file, as `returnMode` says. With `3` you get an object.
labels: [Documented, Known from use]
manual: pp. 1-76–1-77
---

## Example

```pcm
foo = selectFileDialog("results", "*.txt", "Pick a file", 0)
display(foo)  // the full path of the file you chose
```

## Notes

- **Documented:** You can stop after any argument. To give a later one, such as `title`, you write the ones before it first (2021 manual, p. 1-76).
- **Documented:** The names you can use for `directory` are the same as for [`directoryPath`](/docs/reference/functions/directoryPath.md) (p. 1-77).
- **Documented:** With `returnMode` 3, you can ask the object for `.head`, `.tail` and `.asString`. The manual doesn't say what each gives (p. 1-77). See [Selected file](/docs/reference/attributes.md#selected-file).
- **Known from use:** If the operator clicks Cancel or closes the dialog, you get `9999`. Check for it before you use the answer.
- **Not verified:** How to skip an argument in the middle and still give a later one.
- **Not verified:** How to offer more than one type of file in `filter`.
