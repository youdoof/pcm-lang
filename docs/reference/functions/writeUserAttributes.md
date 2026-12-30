---
name: writeUserAttributes
group: File Handling
task: Characteristic attributes
description: Writes characteristic attributes and their values to a text file with tabs between the columns.
calls:
  - writeUserAttributes([fileName], [attribute], ...)
arguments:
  - name: fileName
    type: String
    text: The file to write. With no arguments at all, you get `userattributes.txt` in the measurement plan's folder.
  - name: attribute
    type: String
    text: The name of an attribute to write. With no arguments at all, you get all of them.
labels: [Documented]
manual: pp. 1-82–1-83
---

## Notes

- **Documented:** With a file name and attribute names, the file goes into the measurement plan's folder and holds those attributes.
- **Documented:** The first line of the file holds the column headings. Each line after that holds the name of a characteristic and its values.
- **Not verified:** Whether you can give attribute names without a file name. The manual describes them only after one.
- **Not verified:** Where the file goes if you give a full path, and what happens if a file with that name already exists.
