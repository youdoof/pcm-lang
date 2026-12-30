---
name: waitForFile
group: File Handling
task: Find folders and files
description: "Stops the run until a file is available, a waiting time is over or the directory proves missing."
calls:
  - waitForFile(fileName, [message], [showName], [timeout], [reportText], [checkDirectory])
arguments:
  - name: fileName
  - name: message
  - name: showName
  - name: timeout
  - name: reportText
  - name: checkDirectory
labels: [Documented]
manual: p. 1-77
old_notes: "The manual brackets the last five parameters together, as one optional group (p. 1-78). `showName` and `checkDirectory` are 0 for no and 1 for yes; `timeout` is in seconds. Returns 0 when the file is available, 1 when the time is over and 2 when the directory does not exist."
old_citation: "“PCM functions: File commands” (p. 1-77)"
---
