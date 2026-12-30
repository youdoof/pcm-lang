---
name: writeUserAttributes
group: File Handling
task: Characteristic attributes
description: "Writes characteristic attributes with their values to a tab-separated text file."
calls:
  - writeUserAttributes([fileName], [attribute], ...)
arguments:
  - name: fileName
  - name: attribute
labels: [Documented]
manual: p. 1-82
old_notes: "With no parameters, it writes all attributes to `userattributes.txt` in the measurement plan directory. The manual describes `attribute` only after a `fileName`, although its syntax line brackets the two separately (p. 1-82)."
old_citation: "“PCM functions: File commands” (p. 1-82)"
---
