---
name: display
group: Input / Output
task: Show something
description: "Shows text in a window without stopping the CNC run."
calls:
  - display(text)
arguments:
  - name: text
labels: [Documented]
manual: p. 1-67
old_notes: "Three texts are commands instead (p. 1-67): `#displayCLOSE` closes all of these windows, `#displayOFF` ignores further `display` calls, and `#displayON` allows them again."
old_citation: "“PCM functions: Input and output” (p. 1-67)"
---
