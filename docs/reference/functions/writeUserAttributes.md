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
    text: The file to write, with or without a path. With no arguments at all, you get `userattributes.txt` in the measurement plan's folder.
  - name: attribute
    type: unknown
    text: An attribute to write. Add as many as you need. With no arguments at all, you get all of them.
labels: [Documented]
manual: pp. 1-82–1-83
---

## Notes

- **Documented:** With a file name and attributes, the file goes into the measurement plan's folder and holds those attributes.
- **Documented:** The first line of the file holds the column headings. Each line after that holds the name of a characteristic and its values.
- **Not verified:** How you write an attribute, for example as a name in quotes. The manual shows only placeholders.
- **Not verified:** What you get with a file name alone, or with attributes but no file name. The manual's text describes neither.
- **Not verified:** Where the file goes if you give a path. The manual's syntax line allows one, but its text names only the measurement plan's folder.
- **Not verified:** What happens if a file with that name already exists.
