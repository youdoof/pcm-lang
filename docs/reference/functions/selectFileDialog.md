---
name: selectFileDialog
group: File Handling
task: Find folders and files
description: "Lets the user choose a file in a dialog and returns its path or name."
calls:
  - selectFileDialog([directory], [filter], [title], [returnMode])
arguments:
  - name: directory
  - name: filter
  - name: title
  - name: returnMode
labels: [Documented]
manual: p. 1-76
old_notes: "Each parameter can only follow the one before it. `directory` is a path or a symbolic name (p. 1-77); left blank, it is the measurement plan directory. `returnMode` 0 or blank returns the full path, 1 the file name, 2 the directory and 3 a file object, which can be read with `.head`, `.tail` and `.asString`. The manual’s syntax line closes the parenthesis too early, after `directory name`."
old_citation: "“PCM functions: File commands” (p. 1-76)"
---
