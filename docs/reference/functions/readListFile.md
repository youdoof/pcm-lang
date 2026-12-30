---
name: readListFile
group: File Handling
task: Read and write text files
description: Makes a list from the lines of a text file.
calls:
  - readListFile(fileName)
arguments:
  - name: fileName
    type: String
    text: The file to read. For a bare file name, CALYPSO looks in the measurement plan's folder first.
returns:
  type: List
  text: A list with one String for each line of the file.
labels: [Documented, Known from use]
manual: p. 1-74
---

## Example

```pcm
foo = readListFile(getActualInspectionDir() + "\foo.txt")
bar = getParameterNamed(foo, 1)
display(bar)  // the first line of foo.txt
```

## Notes

- **Documented:** For a bare file name, CALYPSO searches the folder of the measurement plan and then the general folder for measurement plans (2021 manual, p. 1-74).
- **Documented:** Use [`getParameterNamed`](/docs/reference/functions/getParameterNamed.md) with a number to get one item. Each item is a *String*, so the manual turns the first one into a *Number* with [`val`](/docs/reference/functions/val.md) before it uses it (p. 1-119).
- **Documented:** You can hand the list to [`addCF`](/docs/reference/functions/addCF.md), for example to choose what to measure from a file (p. 1-74).
- **Documented:** Put the file name in quotes. One example in the manual leaves them out (p. 1-74), others have them (pp. 1-55, 1-119).
- **Known from use:** If reading fails, you get `9999` and not a *List*. Check with [`fileExists`](/docs/reference/functions/fileExists.md) that the file is there before you read it.
- **Not verified:** Whether files that are not plain ASCII, such as UTF-8, are read correctly. The manual says ASCII.
- **Not verified:** Whether a failure also stops the run.
- **Not verified:** What happens if you give a folder and a file name with a comma between them. Join them into one *String* with `+`, as in the example.
