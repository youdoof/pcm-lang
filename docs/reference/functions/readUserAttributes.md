---
name: readUserAttributes
group: File Handling
task: Characteristic attributes
description: Reads characteristic attributes from a text file with tabs between the columns.
calls:
  - readUserAttributes(fileName)
arguments:
  - name: fileName
    type: String
    text: The file to read.
labels: [Documented]
manual: p. 1-75
---

## Notes

- **Documented:** After the call, you can use the attributes in CALYPSO.
- **Documented:** Put tabs between the columns. The first line holds the headings: the identifier in the first column, then one attribute keyword in each column. Each line after that holds the name of a characteristic and its values.
- **Documented:** If you edit the file in a spreadsheet program, save it as plain ASCII text with tabs as separators.
- **Documented:** To edit the attributes in CALYPSO afterwards, the file `userattributes.ini` needs entries with the same keywords.
- [`writeUserAttributes`](/docs/reference/functions/writeUserAttributes.md) writes characteristic attributes to a file.
- **Not verified:** Which folder a bare file name is read from.
