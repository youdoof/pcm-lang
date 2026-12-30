---
name: waitForFile
group: File Handling
task: Find folders and files
description: Stops the run until a file is there, a waiting time is over, or the folder proves to be missing.
calls:
  - waitForFile(fileName)
  - waitForFile(fileName, message, showName, timeout, reportText, checkDirectory)
arguments:
  - name: fileName
    type: String
    text: The file to wait for, with a full or a relative path.
  - name: message
    type: String
    text: The text on the screen while the run waits.
  - name: showName
    type: Number
    text: "`1` shows the file name, `0` does not."
  - name: timeout
    type: Number
    text: The longest time to wait, in seconds.
  - name: reportText
    type: String
    text: The message in the report when the waiting time is over.
  - name: checkDirectory
    type: Number
    text: "`1` checks that the folder exists, `0` does not."
returns:
  type: Number
  text: "`0` if the file is there, `1` if the waiting time is over, `2` if the folder does not exist."
labels: [Documented]
manual: pp. 1-77–1-78
---

## Notes

- Check the result before you use the file: only `0` means that the file is there.
- **Documented:** The manual shows the five arguments after `fileName` as one optional group.
- **Not verified:** Whether you can give only some of those five, such as only a waiting time, and what CALYPSO does for the ones you leave out.
- **Not verified:** Which folder a relative path starts from.
